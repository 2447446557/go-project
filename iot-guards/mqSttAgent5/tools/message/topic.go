package message

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

var (
	DataTopic   string
	ChangeTopic map[string]string
)

func initTopic(ctx context.Context) {
	cfg, err := g.Cfg().Get(ctx, "message.topic")

	if err != nil {
		glog.Error(ctx, "获取配置文件中的 message.topic 出错")
	}
	topic := cfg.MapStrVar()

	DataTopic = topic["dataTopic"].String()
	ChangeTopic = map[string]string{
		"st": topic["stChangeTopic"].String(),
		"sc": topic["scChangeTopic"].String(),
		"sf": topic["sfChangeTopic"].String(),
	}
}
