package base

import (
	"context"
	v1 "dirac/api/v1/base/v1"
)

type manufacturerController struct{}

func Manufacturer() *manufacturerController {
	return &manufacturerController{}
}

func (c *manufacturerController) GetManufacturer(ctx context.Context, req *v1.GetManufacturerReq) (*v1.GetManufacturerRes, error) {
	return v1.RegisterBaseAPIHTTPServer().GetManufacturer(ctx, req)
}

// CreateManufacturer @summary 新增云网关
func (c *manufacturerController) CreateManufacturer(ctx context.Context, req *v1.CreateManufacturerReq) (res *v1.CreateManufacturerRes, err error) {
	return v1.RegisterBaseAPIHTTPServer().CreateManufacturer(ctx, req)
}
