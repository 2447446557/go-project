package message

import (
	"encoding/json"
	"fmt"
	"messier/app/dao"
	"messier/app/iot/guard/device"
	"messier/app/iot/guard/device/commInterface"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/util/gconv"
	lua "github.com/yuin/gopher-lua"
)

type TestData struct {
	AddressIp        string `json:"addressIp"`        //目标设备地址
	Baud             string `json:"baud"`             //波特率
	CollectParam     string `json:"collectParam"`     //
	DataBit          string `json:"dataBit"`          //数据位
	Offset           string `json:"offset"`           //偏移量
	ParityBit        string `json:"parityBit"`        //校验位
	PluginId         string `json:"pluginId"`         //插件ID
	PluginType       string `json:"pluginType"`       //插件类型
	DevicePluginType string `json:"devicePluginType"` //插件类型
	ProjectCode      string `json:"projectCode"`      //项目编码
	SerialPorts      string `json:"serialPorts"`      //串口
	Sn               string `json:"sn"`               //网关序列号
	StopBit          string `json:"stopBit"`          //停止位
}

func CollectionDeal(subData *SubData) (res map[string]string, err error) {
	res = map[string]string{
		"rxStr":   "",
		"message": "",
	}
	var data *TestData
	err = gconv.Scan(subData.Data, &data)
	if err != nil {
		glog.Error("结构体解析错误")
		res["message"] = "结构体解析错误"
		return
	}
	//获取插件相关信息
	pluginInfo, err := GetDeviceTSLTemplate(data.PluginType)
	if err != nil {
		glog.Error("插件相关信息解析错误")
		res["message"] = "插件相关信息解析错误"
		return
	}

	// 查看是否已经存在通讯接口
	var comm commInterface.CommunicationInterface
	for _, communicationInterface := range commInterface.CommunicationInterfaceMap {
		if communicationInterface.GetParamName() == data.SerialPorts {
			comm = communicationInterface
			break
		}
	}

	// 初始化通讯
	comm = &commInterface.CommunicationModbusRtuTemplate{
		CommunicationBase: commInterface.CommunicationBase{
			Type:   "ModbusRtu",
			Status: 1,
		},
		Param: commInterface.ModbusRtuInterfaceParam{
			Name:     data.SerialPorts,
			BaudRate: data.Baud,
			DataBits: data.DataBit,
			StopBits: data.StopBit,
			Parity:   data.ParityBit,
			Timeout:  3000,
			Interval: 1500,
		},
	}
	comm.Open()

	coll := &device.CollectInterfaceTemplate{
		CommQueueManage: device.NewCommunicationManageTemplate(),
		CommInterface:   comm,
	}
	//将lua文件加载到虚拟机中
	if err = InitLua(coll, pluginInfo); err != nil {
		res["message"] = err.Error()
		return
	}
	//发送命令到响应的采集接口
	cmd := device.CommunicationCmdTemplate{}
	cmd.DeviceName = pluginInfo.Name
	node := &device.NodeTemplate{
		Type:       data.PluginType,
		PluginType: data.DevicePluginType,
		Addr:       data.AddressIp,
		Offset:     data.Offset,
		Properties: pluginInfo.Properties,
	}

	cmdRX, rxStr := DealCollMessage(coll, node)
	message := ""
	for i, v := range cmdRX.Send {
		lenR := len(cmdRX.Receive)
		if lenR > i {
			message = fmt.Sprintf("向 %s \n发送: %X \n接收: %X", data.SerialPorts, v, cmdRX.Receive[i])
		} else {
			message = fmt.Sprintf("向 %s \n发送: %X \n接收: 空", data.SerialPorts, v)
		}
	}

	if !cmdRX.Status {
		message = fmt.Sprintf("%s 设备节点通讯失败, RxBuf: %X", message, cmdRX.RxBuf)
		if cmdRX.Err != "" {
			message = fmt.Sprintf("\n\n错误信息: %v", cmdRX.Err)
		} else {
			message = fmt.Sprintf("\n\n错误信息: 空")
		}
		return res, fmt.Errorf("设备节点通讯失败，err: %s, RxBuf: %X", cmdRX.Err, cmdRX.RxBuf)
	}
	if message == "" && cmdRX.Err != "" {
		message = fmt.Sprintf("\n\n错误信息: %v", cmdRX.Err)
	}
	res["rxStr"] = rxStr
	res["message"] = message
	return
}

func DealCollMessage(coll *device.CollectInterfaceTemplate, node *device.NodeTemplate) (rxResult device.CommunicationRxTemplate, rxStr string) {
	//获取采集结果
	rxResult = device.CommunicationRxTemplate{}

	rxResult = coll.CommQueueManage.CommunicationTestDataStateMachine(
		coll.CommInterface,
		node,
		coll.TSLLuaStateMap,
	)

	//结果处理
	variableData := make([]string, 0)
	for _, p := range node.Properties {
		variable := fmt.Sprintf("%s:", p.Name)
		// 取出切片中最后一个值
		if len(p.Value) > 0 {
			index := len(p.Value) - 1
			variable = fmt.Sprintf("%s:%v", p.Name, p.Value[index].Value)
		}
		variableData = append(variableData, variable)
	}
	rxStr = gstr.Join(variableData, "；")

	return rxResult, rxStr
}

func InitLua(coll *device.CollectInterfaceTemplate, pluginInfo *device.DeviceTSLTemplate) error {

	err, lState := pluginInfo.DeviceTSLOpenPlugin()
	if err != nil {
		err = gerror.New(fmt.Sprintf("open device tsl plugin failed,err: %v", err))
		glog.Errorf("open device tsl plugin failed,err:%v", err)
		return err
	}
	if lState == nil {
		err = gerror.New(fmt.Sprintf("%s init lua state failed", pluginInfo.Name))
		glog.Error("init lua state failed ", pluginInfo.Name)
		return err
	}
	coll.TSLLuaStateMap = map[string]*lua.LState{pluginInfo.Plugin: lState}
	return nil
}

func GetDeviceTSLTemplate(plugin string) (res *device.DeviceTSLTemplate, err error) {
	pluginInfo, err := dao.GuardDeviceTsl.Get(plugin)
	if err != nil {
		glog.Errorf("open device tsl plugin failed,err:%v", err)
		return res, err
	}
	properties := make([]device.DeviceTSLPropertyTemplate, 0)

	if pluginInfo.Properties != nil && len(pluginInfo.Properties) > 0 {

		err = json.Unmarshal(pluginInfo.Properties, &properties)
		if err != nil {
			glog.Errorf("properties 解析出错")
			return res, err
		}

	}

	res = &device.DeviceTSLTemplate{
		Name:       pluginInfo.Name,
		Explain:    pluginInfo.Explain,
		Plugin:     pluginInfo.Plugin,
		Protocol:   pluginInfo.Protocol,
		Version:    pluginInfo.Version,
		Date:       pluginInfo.Date,
		Source:     pluginInfo.Source,
		Properties: properties,
		Services:   make([]device.DeviceTSLServiceTempalte, 0),
		Status:     pluginInfo.Status,
	}
	return res, err
}
