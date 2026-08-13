package service

import (
	"messier/app/define"
	"messier/app/iot/guard/device"
)

// GetDeviceCount 获取当前设备在线离线数量
// @Summary 获取当前设备在线离线数量
// @X-module  {"name": "system"}
// @Tags 设备统计信息,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=device.GuardBaseDevice} "成功返回"
// @Router /system/monitor/iot/device [get]
func GetDeviceCount() (*device.GuardBaseDevice, error) {
	ret := device.GetDeviceCount()
	return ret, nil
}

// GetCommCount
// @Summary 获取当前通讯丢包率
// @X-module  {"name": "system"}
// @Tags 设备统计信息,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=define.GuardBaseComm} "成功返回"
// @Router /system/monitor/iot/comm [get]
func GetCommCount() (*define.GuardBaseComm, error) {
	ret := &define.GuardBaseComm{
		Percent: device.GetDevicePacketLoss(),
	}
	return ret, nil
}
