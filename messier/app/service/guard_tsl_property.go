package service

import (
	"fmt"
	"messier/app/define"
	"messier/app/iot/guard/device"
)

// AddDeviceTSLProperty
// @Summary 增加设备物模型属性
// @Description 增加设备物模型属性
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param data body define.AddDeviceTSLPropertyReq true "设备模板属性"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl/property [POST]
func AddDeviceTSLProperty(data *define.AddDeviceTSLPropertyReq) error {
	index := -1
	for k, v := range device.DeviceTSLMap {
		if v.Name == data.TSLName {
			index = k
		}
	}
	if index == -1 {
		return fmt.Errorf("TSLName is not exist")
	}

	err := device.DeviceTSLMap[index].DeviceTSLPropertiesAdd(data.Property)
	if err != nil {
		return err
	}
	eventMsg := device.DeviceTSLEventTemplate{
		Type:  device.DeviceTSLMap[index].Plugin,
		Topic: "modify",
	}
	_ = device.DeviceTSLMap[index].Event.Publish("modify", eventMsg)
	return nil
}

// ModifyDeviceTSLProperty
// @Summary 修改设备物模型属性
// @Description 修改设备物模型属性
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param data body define.AddDeviceTSLPropertyReq true "设备模板属性"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl/property [PUT]
func ModifyDeviceTSLProperty(data *define.AddDeviceTSLPropertyReq) error {
	index, err := device.GetDeviceTslIndex(data.TSLName)
	if err != nil {
		return err
	}

	err = device.DeviceTSLMap[index].DeviceTSLPropertiesModify(&data.Property)
	if err != nil {
		return err
	}

	eventMsg := device.DeviceTSLEventTemplate{
		Type:  device.DeviceTSLMap[index].Plugin,
		Topic: "modify",
	}
	_ = device.DeviceTSLMap[index].Event.Publish("modify", eventMsg)
	return nil
}

// DeleteDeviceTSLProperties
// @Summary 删除设备物模型属性
// @Description 删除设备物模型属性
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param data body define.DeleteDeviceTSLPropertiesReq true "设备模板属性"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl/properties [DELETE]
func DeleteDeviceTSLProperties(data *define.DeleteDeviceTSLPropertiesReq) error {
	index, err := device.GetDeviceTslIndex(data.TSLName)
	if err != nil {
		return err
	}

	propertyNames := make([]string, 0)
	for _, v := range data.Properties {
		propertyNames = append(propertyNames, v.Name)
	}
	err = device.DeviceTSLMap[index].DeviceTSLPropertiesDelete(propertyNames)
	if err != nil {
		return err
	}

	eventMsg := device.DeviceTSLEventTemplate{
		Type:  device.DeviceTSLMap[index].Plugin,
		Topic: "modify",
	}
	_ = device.DeviceTSLMap[index].Event.Publish("modify", eventMsg)
	return nil
}

// GetDeviceTSLProperties
// @Summary 获取设备物理模型属性
// @Description 获取设备物理模型属性
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param tslName query string true "设备模板名字"
// @Success 200 {object} response.Response{data=[]device.DeviceTSLPropertyTemplate}  "成功返回"
// @Router /api/v1/guard/device/tsl/properties [GET]
func GetDeviceTSLProperties(data *define.TslName) ([]device.DeviceTSLPropertyTemplate, error) {
	tslProperty := make([]device.DeviceTSLPropertyTemplate, 0)
	for _, v := range device.DeviceTSLMap {
		if v.Name == data.TSLName {
			tslProperty = append(tslProperty, v.Properties...)
			return tslProperty, nil
		}
	}
	return nil, fmt.Errorf("tslName is not exist")
}
