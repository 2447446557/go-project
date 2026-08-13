package service

import (
	"encoding/json"
	"fmt"
	"messier/app/define"
	"messier/app/iot/guard/device"
)

// AddDeviceTSLService
// @Summary 增加设备物模型服务
// @Description 增加设备物模型服务
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param data body define.AddDeviceTSLServiceReq true "设备模板服务"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl/service [POST]
func AddDeviceTSLService(data *define.AddDeviceTSLServiceReq) error {
	index, err := device.GetDeviceTslIndex(data.TSLName)
	if err != nil {
		return err
	}

	return device.DeviceTSLMap[index].DeviceTSLServicesAdd(data.Service)
}

// ModifyDeviceTSLService
// @Summary 修改设备物模型服务
// @Description 修改设备物模型服务
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param data body define.AddDeviceTSLServiceReq true "设备模板信息"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl/service [PUT]
func ModifyDeviceTSLService(data *define.AddDeviceTSLServiceReq) error {
	index, err := device.GetDeviceTslIndex(data.TSLName)
	if err != nil {
		return err
	}

	return device.DeviceTSLMap[index].DeviceTSLServicesModify(data.Service)
}

// DeleteDeviceTSLServices
// @Summary 删除设备物模型服务
// @Description 删除设备物模型服务
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param data body define.DeleteDeviceTSLServiceReq true "设备模板信息"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl/services [DELETE]
func DeleteDeviceTSLServices(data *define.DeleteDeviceTSLServiceReq) error {
	index, err := device.GetDeviceTslIndex(data.TSLName)
	if err != nil {
		return err
	}

	return device.DeviceTSLMap[index].DeviceTSLServicesDelete(data.Services)
}

// InvokeService
// @Summary 调用节点服务
// @Description 调用节点服务
// @X-module  {"name":"guard"}
// @Tags collection,node,f20221101NEW
// @Accept json
// @Product json
// @Param data body define.InvokeService true "采集接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/service [POST]
func InvokeService(data *define.InvokeService) error {

	device.CollectInterfaceMap.Lock.Lock()
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	device.CollectInterfaceMap.Lock.Unlock()
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	cmd := device.CommunicationCmdTemplate{}
	cmd.CollInterfaceName = data.CollInterfaceName
	cmd.DeviceName = data.DeviceName
	cmd.FunName = data.ServiceName
	paramStr, _ := json.Marshal(data.ServiceParam)
	cmd.FunPara = string(paramStr)
	cmdRX := coll.CommQueueManage.CommunicationManageAddEmergency(cmd)
	if !cmdRX.Status {
		return fmt.Errorf("设备节点通讯失败")
	}
	return nil
}

func Import(data *define.Import) error {
	return nil
}
