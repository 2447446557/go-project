package commInterface

import (
	"fmt"
	"github.com/gogf/gf/text/gstr"
	"messier/app/dao"
	"messier/app/util/common"
	"strconv"
	"time"

	"github.com/goburrow/modbus"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

type ModbusRtuInterfaceParam struct {
	Name     string `json:"name"`     // 地址
	BaudRate string `json:"baudRate"` // 波特率
	DataBits string `json:"dataBits"` //数据位: 5, 6, 7 or 8 (default 8)
	StopBits string `json:"stopBits"` //停止位: 1 or 2 (default 1)
	Parity   string `json:"parity"`   //校验: N - None, E - Even, O - Odd (default E),(The use of no parity requires 2 stop bits.)
	Timeout  int    `json:"timeout"`  //通信超时
	Interval int    `json:"interval"` //通信间隔
}

type CommunicationModbusRtuTemplate struct {
	CommunicationBase
	Param   ModbusRtuInterfaceParam  `json:"param"` //接口参数
	Handler *modbus.RTUClientHandler `json:"-"`     //通信句柄
}

var CommunicationModbusRtuMap = make([]*CommunicationModbusRtuTemplate, 0)

func (c *CommunicationModbusRtuTemplate) Open() bool {
	if c.Status != 1 {
		return false
	}

	serialParam := c.Param
	name := serialParam.Name
	if gstr.Contains(serialParam.Name, "COM") {
		if gconv.Int(gstr.StrEx(name, "COM")) >= 10 {
			name = fmt.Sprintf("\\\\.\\%s", name)
		}
	}
	handler := modbus.NewRTUClientHandler(name)

	serialBaud, _ := strconv.Atoi(serialParam.BaudRate)
	handler.BaudRate = serialBaud

	dataBits, _ := strconv.Atoi(serialParam.DataBits)
	handler.DataBits = dataBits

	handler.Parity = serialParam.Parity

	stopBits, _ := strconv.Atoi(serialParam.StopBits)
	handler.StopBits = stopBits

	handler.SlaveId = 1
	handler.Timeout = time.Duration(serialParam.Timeout) * time.Millisecond

	// 连接
	err := handler.Connect()
	if err != nil {
		glog.Errorf("%v ModbusRtu handler connected failed : %s", serialParam.Name, err)
		handler.Close()
		return false
	}
	c.RunStatus = CommunicateOn
	c.Handler = handler
	return true
}

func (c *CommunicationModbusRtuTemplate) Close() bool {
	if c.Handler == nil {
		glog.Errorf("ModbusRtu [%s] 文件句柄不存在", c.Param.Name)
		return false
	}
	err := c.Handler.Close()
	if err != nil {
		glog.Errorf("ModbusRtu [%s]关闭失败 %v", c.Param.Name, err)
		return false
	}
	glog.Debugf("ModbusRtu [%s]关闭成功", c.Param.Name)
	return true
}

func (c *CommunicationModbusRtuTemplate) WriteData(data []byte) ([]byte, error) {
	if c.Handler != nil {
		buf, err := c.Handler.Send(data)
		if err != nil {
			glog.Errorf("ModbusRtu [%s] 发送失败 %v", c.Param.Name, err)
			return []byte{}, err
		}
		return buf, nil
	} else {
		c.Open()
	}
	return []byte{}, nil
}
func (c *CommunicationModbusRtuTemplate) ReadData(data []byte) int {

	if c.Handler != nil {
		return 0
	}
	return 0
}

func (c *CommunicationModbusRtuTemplate) GetName() string {
	return c.Name
}
func (c *CommunicationModbusRtuTemplate) GetParamName() string {
	return c.Param.Name
}

func (c *CommunicationModbusRtuTemplate) GetTimeOut() int {
	return c.Param.Timeout
}

func (c *CommunicationModbusRtuTemplate) GetInterval() int {
	return c.Param.Interval
}

func (c *CommunicationModbusRtuTemplate) GetType() int {
	return CommTypeSerial
}

func (c *CommunicationModbusRtuTemplate) GetTypeName() string {
	return "ModbusRtu"
}

func (c *CommunicationModbusRtuTemplate) GetId() uint {
	return c.Id
}

func (c *CommunicationModbusRtuTemplate) UpdateName(name string) {
	c.Name = name
}

func (c *CommunicationModbusRtuTemplate) Reset() {

}

func ReadCommModbusRtuInterfaceListFromDB() bool {

	commModbusRtuInterfaceData, err := dao.GuardCommunication.GetsByType(common.GuardModbusRtu)
	if err != nil {
		return false
	}
	for _, d := range commModbusRtuInterfaceData {
		t := CommunicationModbusRtuTemplate{
			CommunicationBase: CommunicationBase{
				Name:      d.Name,
				Type:      d.Type,
				Id:        uint(d.Id),
				Status:    d.Status,
				RunStatus: CommunicateOff,
			},
		}
		param := ModbusRtuInterfaceParam{}
		err = gconv.Scan(d.Param, &param)
		if err != nil {
			glog.Errorf("通信接口[ModbusRtu]通信接口格式化失败 %v", err)
			return false
		}
		t.Param = param
		CommunicationModbusRtuMap = append(CommunicationModbusRtuMap, &t)
	}
	glog.Debugf("打开通信接口[ModbusRtu]通信接口成功")
	return true
}
