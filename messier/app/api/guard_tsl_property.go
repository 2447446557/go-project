package api

import (
	"fmt"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
	"messier/app/define"
	"messier/app/service"
)

func (t tsl) AddDeviceTSLProperty(r *ghttp.Request) {
	var data *define.AddDeviceTSLPropertyReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.AddDeviceTSLProperty(data)
	if err != nil {
		t.FailJsonExit(r, "新增设备属性失败")
	}
	t.SusJsonExit(r, "新增设备属性成功")
}

func (t tsl) ModifyDeviceTSLProperty(r *ghttp.Request) {
	var data *define.AddDeviceTSLPropertyReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.ModifyDeviceTSLProperty(data)
	if err != nil {
		t.FailJsonExit(r, fmt.Sprintf("修改设备属性失败 %v", err.Error()))
	}
	t.SusJsonExit(r, "修改设备属性成功")
}

func (t tsl) DeleteDeviceTSLProperties(r *ghttp.Request) {
	var data *define.DeleteDeviceTSLPropertiesReq
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.DeleteDeviceTSLProperties(data)
	if err != nil {
		t.FailJsonExit(r, "删除设备属性失败")
	}
	t.SusJsonExit(r, "删除设备属性成功")
}

func (t tsl) GetDeviceTSLProperties(r *ghttp.Request) {
	var data *define.TslName
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	res, err := service.GetDeviceTSLProperties(data)
	if err != nil {
		t.FailJsonExit(r, "获取设备属性失败")
	}
	t.SusJsonExit(r, res)

}
