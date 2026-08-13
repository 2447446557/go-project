package control

import (
	"context"
	"dirac/internal/dao"
	"dirac/internal/model/entity"
	"dirac/utility/message"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

func ControlUnresponsiveSend(ctx context.Context, messageId string) {
	var history []*entity.DeviceControlHistory

	err := dao.DeviceControlHistory.Ctx(ctx).Where(g.Map{
		dao.DeviceControlHistory.Columns().MessageId: messageId,
		dao.DeviceControlHistory.Columns().Status:    0,
	}).Scan(&history)
	if err != nil {
		glog.Error(ctx, "ControlUnresponsive err: ", err)
		return
	}
	for _, v := range history {
		data := g.Map{
			"status":        v.Status,
			"channel":       v.ChannelId,
			"recordId":      v.RecordId,
			"controlTime":   v.UpdatedAt,
			"failureReason": "网关未响应",
		}
		message.DeviceControl(ctx, v.MessageId, data)
	}

	return
}
