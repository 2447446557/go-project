package api

import (
	"fmt"
	"messier/app/define"
	"messier/app/service"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type tsl struct {
	SystemBase
}

var Tsl = new(tsl)

func (t tsl) DeleteDeviceTSL(r *ghttp.Request) {
	var data *define.TslId
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.DeleteDeviceTSL(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r)
}

func (t tsl) ModifyDeviceTSL(r *ghttp.Request) {
	var data *define.ModifyTslInfo
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.ModifyDeviceTSL(data)
	if err != nil {
		t.FailJsonExit(r, fmt.Sprintf("修改设备%v失败", data.TSLName))
	}

	t.SusJsonExit(r)
}

func (t tsl) GetDeviceTSL(r *ghttp.Request) {
	var data *define.TslList
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	res, err := service.GetDeviceTSL(data)
	if err != nil {
		t.FailJsonExit(r, fmt.Sprintf("获取设备TSL失败"))
	}

	t.SusJsonExit(r, res)
}

func (t tsl) GetDeviceTSLContents(r *ghttp.Request) {
	var data *define.TslName
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	res, err := service.GetDeviceTSLContents(data)
	if err != nil {
		t.FailJsonExit(r, fmt.Sprintf("获取设备%v失败", data.TSLName))
	}
	t.SusJsonExit(r, res)
}

func (t tsl) ImportDeviceTSLPlugin(r *ghttp.Request) {
	var data = &define.ImportDeviceTSLPluginReq{}

	file := r.GetUploadFile("file")
	if file == nil {
		t.FailJsonExit(r, "设备插件上传失败")
	}
	data.File = file

	err := service.ImportDeviceTSLPlugin(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "导入设备插件成功")
}

func (t tsl) SetDeviceTSLStatus(r *ghttp.Request) {
	var data *define.SetTslStatus
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.SetDeviceTSLStatus(data)
	if err != nil {
		t.FailJsonExit(r, fmt.Sprintf("设置状态失败 %v", err.Error()))
	}
	t.SusJsonExit(r, "设置状态成功")
}
