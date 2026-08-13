package debug

import (
	"context"
	"dirac/utility/cron"
	"github.com/gogf/gf/v2/os/gtime"
)

type debugController struct{}

func D() *debugController {
	return &debugController{}
}

type UpdateInfluxDataReq struct {
	Channel []string    `json:"channel"`
	Start   *gtime.Time `json:"start"`
	End     *gtime.Time `json:"end"`
	PrjId   string      `json:"prjId"`
}

type UpdateInfluxRes struct {
}

func (c *debugController) UpdateInflux(ctx context.Context, req *UpdateInfluxDataReq) (res *UpdateInfluxRes, err error) {
	cron.Update(ctx, req.Channel, req.Start, req.End, req.PrjId)
	return &UpdateInfluxRes{}, nil
}
