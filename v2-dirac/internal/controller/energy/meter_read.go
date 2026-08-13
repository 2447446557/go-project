package energy

import (
	"context"
	v1 "dirac/api/v1/energy"
)

type readController struct{}

func Read() *readController {
	return &readController{}
}

type IRead interface {
}

// @summary 新增
func (g *readController) CreateMeterRead(ctx context.Context, req *v1.CreateMeterReadReq) (res *v1.CreateMeterReadRes, err error) {
	res, err = v1.RegisterMeterReadHTTPServer().CreateMeterRead(ctx, req)
	return
}

// @summary 修改
func (g *readController) UpdateMeterRead(ctx context.Context, req *v1.CreateMeterReadReq) (res *v1.CreateMeterReadRes, err error) {
	// 保持历史行为：PUT 仍走 CreateMeterRead（与线上一致）
	res, err = v1.RegisterMeterReadHTTPServer().CreateMeterRead(ctx, req)
	return
}

// @summary 删除
func (g *readController) DeleteMeterRead(ctx context.Context, req *v1.DeleteMeterReadReq) (res *v1.CreateMeterReadRes, err error) {
	res, err = v1.RegisterMeterReadHTTPServer().DeleteMeterRead(ctx, req)
	return
}
