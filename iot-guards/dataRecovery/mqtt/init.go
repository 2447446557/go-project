package mqtt

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

type MqttConfig struct {
	Broker   string //服务器地址
	ClientID string //客户端id
	UserName string //用户名
	Password string //密码
}

var MqttConfigInfo *MqttConfig

func Init(ctx context.Context) {
	InitConfig(ctx)
	NewMqttClient(ctx)
}

func InitConfig(ctx context.Context) {
	cfg, err := g.Cfg().Get(ctx, "mqtt")
	if err != nil {
		glog.Error(ctx, "获取mqtt配置文件出错, err: ", err)
	}

	err = cfg.Scan(&MqttConfigInfo)
	if err != nil {
		glog.Error(ctx, "mqtt配置参数解析出错, err: ", err)
	}
}
