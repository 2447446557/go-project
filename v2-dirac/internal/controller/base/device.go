package base

import (
	"context"
	v1 "dirac/api/v1/base/v1"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type deviceController struct{}

func Device() *deviceController {
	return &deviceController{}
}

func (c *deviceController) RegisterDevice(ctx context.Context, req *v1.RegisterDeviceReq) (res *v1.RegisterDeviceRes, err error) {
	return v1.RegisterDeviceAPIHTTPServer().RegisterDevice(ctx, req)
}

func (c *deviceController) GetRegisterTemplate(r *ghttp.Request) {
	var req *v1.GetRegisterTemplateReq
	err := r.Parse(&req)
	if err != nil {
		r.Response.WriteJsonExit(g.Map{"code": -1, "message": "参数解析失败"})
		return
	}

	file, err := v1.RegisterDeviceAPIHTTPServer().GetRegisterTemplate(r.GetCtx(), req)
	if err != nil {
		r.Response.WriteJsonExit(g.Map{"code": -1, "message": err.Error()})
		return
	}
	r.Response.ServeFileDownload(file.File)
	return
}

// @summary 获取注册的历史
func (c *deviceController) GetRegisterHistory(ctx context.Context, req *v1.GetRegisterHistoryReq) (res *v1.GetRegisterHistoryRes, err error) {
	return v1.RegisterDeviceAPIHTTPServer().GetRegisterHistory(ctx, req)
}

// @summary 安装设备
func (c *deviceController) InstallDevice(ctx context.Context, req *v1.InstallDeviceReq) (res *v1.InstallDeviceRes, err error) {
	return v1.RegisterDeviceAPIHTTPServer().InstallDevice(ctx, req)
}

// @summary 删除设备
func (c *deviceController) DeleteDevice(ctx context.Context, req *v1.DeleteDeviceReq) (res *v1.DeleteDeviceRes, err error) {
	return v1.RegisterDeviceAPIHTTPServer().DeleteDevice(ctx, req)
}

// @summary 单个设备控制
func (c *deviceController) DeviceControlOne(ctx context.Context, req *v1.DeviceControlOneReq) (res *v1.DeviceControlOneRes, err error) {
	return v1.RegisterDeviceAPIHTTPServer().DeviceControlOne(ctx, req)
}

// @summary 批量设备控制
func (c *deviceController) DeviceControlBatch(ctx context.Context, req *v1.BatchDeviceControlOneReq) (res *v1.DeviceControlOneRes, err error) {
	return v1.RegisterDeviceAPIHTTPServer().DeviceControlBatch(ctx, req)
}

// @summary 获取控制历史
func (c *deviceController) GetDeviceControlHistory(ctx context.Context, req *v1.GetDeviceControlHistoryReq) (res *v1.GetDeviceControlHistoryRes, err error) {
	return v1.RegisterDeviceAPIHTTPServer().GetDeviceControlHistory(ctx, req)
}

// @summary 修改fAgent采集的频率
func (c *deviceController) UpdateFrequency(ctx context.Context, req *v1.UpdateFrequencyReq) (res *v1.UpdateFrequencyRes, err error) {
	return v1.RegisterDeviceAPIHTTPServer().UpdateFrequency(ctx, req)
}
