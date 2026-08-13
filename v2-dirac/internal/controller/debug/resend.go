package debug

import (
	"context"
	"dirac/internal/dao"
	"dirac/internal/model/entity"
	"dirac/utility/message"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type ControlResultResendReq struct {
	Start *gtime.Time `json:"start"`
	End   *gtime.Time `json:"end"`
}

type ControlResultResendRes struct {
}

func (c *debugController) ControlResultResend(ctx context.Context, req *UpdateInfluxDataReq) (res *UpdateInfluxRes, err error) {
	res = &UpdateInfluxRes{}

	var history []*entity.DeviceControlHistory
	err = dao.DeviceControlHistory.Ctx(ctx).WhereBetween(dao.DeviceControlHistory.Columns().CreatedAt, req.Start, req.End).Scan(&history)

	for _, v := range history {
		result := v.Result
		if v.Status == 0 {
			result = "网关未响应"
		}
		data := g.Map{
			"status":        v.Status,
			"channel":       v.ChannelId,
			"recordId":      v.RecordId,
			"controlTime":   v.UpdatedAt,
			"failureReason": result,
		}
		message.DeviceControl(ctx, v.MessageId, data)
	}

	return
}
