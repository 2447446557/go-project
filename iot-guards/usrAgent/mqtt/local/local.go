package local

import (
	"context"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"usrAgent/eventBus"
	"usrAgent/mqtt/config"
)

type Response struct {
	Topic   string
	Payload []byte
}

var EventBus = eventBus.NewBus()

func InitLocal(ctx context.Context) {
	cfg := config.GetConfig(ctx, "mqtt")
	cfg.F = localPayload
	_ = cfg
	Client = config.New(ctx, cfg)
	if Client != nil {
		glog.Debug(ctx, "mqtt init success", cfg)
	}
}

func localPayload(client mqtt.Client, publish mqtt.Message) {
	ctx := gctx.New()
	// 数据解析
	err := EventBus.Publish("topic:mqtt:response", &Response{
		Topic:   publish.Topic(),
		Payload: publish.Payload(),
	})
	if err != nil {
		glog.Errorf(ctx, "eventBus send:%v", err)
	}
}
