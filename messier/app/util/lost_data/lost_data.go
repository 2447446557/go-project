package lost_data

import (
	"context"
	"github.com/gogf/gf/os/glog"
	"messier/app/dao"
)

const Interval = 1 //单位小时

type AddData struct {
	Topic    string `json:"topic"`
	Message  string `json:"message"`
	SendTime string `json:"send_time"`
}

// DataLost 上报失败数据存数据库
func DataLost(ctx context.Context, topic string, message string) {
	data := &AddData{
		Topic:    topic,
		Message:  message,
		SendTime: "",
	}
	_, err := dao.DataLost.Ctx(ctx).Data(data).Insert()
	if err != nil {
		glog.Errorf("insert sqlite failed data: %v, err: %v", data, err)
	}
}
