package base

import (
	"context"
	v1 "dirac/api/v1/base/v1"
)

type sunController struct{}

func Sunrise() *sunController {
	return &sunController{}
}

type ISunrise interface {
}

func (g *sunController) GetSunProject(ctx context.Context, req *v1.GetSunReq) (res *v1.GetSunRes, err error) {
	return v1.RegisterSunAPIHTTPServer().GetSun(ctx, req)
}
