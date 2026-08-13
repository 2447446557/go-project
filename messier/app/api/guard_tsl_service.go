package api

import (
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
	"messier/app/define"
	"messier/app/service"
)

func (t tsl) ExportDeviceTSLPlugin(r *ghttp.Request) {
	var data *define.TslName
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	res, err := service.ExportDeviceTSLPlugin(data)
	if err != nil {
		t.FailJsonExit(r, "导出设备插件失败")
	}
	t.SusFileExit(r, res)
}

func (t tsl) AddDeviceTSLService(r *ghttp.Request) {
	var data *define.AddDeviceTSLServiceReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.AddDeviceTSLService(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "新增设备服务成功")
}

func (t tsl) ModifyDeviceTSLService(r *ghttp.Request) {
	var data *define.AddDeviceTSLServiceReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.ModifyDeviceTSLService(data)
	if err != nil {
		t.FailJsonExit(r, "修改设备服务失败")
	}
	t.SusJsonExit(r, "修改设备服务成功")
}

func (t tsl) DeleteDeviceTSLServices(r *ghttp.Request) {
	var data *define.DeleteDeviceTSLServiceReq
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.DeleteDeviceTSLServices(data)
	if err != nil {
		t.FailJsonExit(r, "删除设备服务失败")
	}
	t.SusJsonExit(r, "删除设备服务成功")
}
