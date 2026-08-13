package mqtt

import (
	mqtt31 "baiqingenergy.com/bqComponent/bq-mq/mqtt3.1"
	"context"
	"errors"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gogf/gf/v2/os/glog"
)

var (
	Client *mqtt31.Client
	conf   *Config
)

func Init(ctx context.Context) {
	cfg := GetConfig(ctx, "mqtt")
	if !cfg.Enable {
		glog.Warning(ctx, "mqtt cloud not enable")
		return
	}
	cfg.F = GetDefaultMessageHandler
	Client = New(ctx, cfg)
	conf = cfg
	ctx = context.WithValue(ctx, "cron", cfg.Cron)
}

func GetDefaultMessageHandler(client mqtt.Client, message mqtt.Message) {}

func Pub(ctx context.Context, sendTopic string, message []byte, respTopic ...string) (err error) {
	if Client != nil {
		err = Client.Pub(sendTopic, message)
	} else {
		return errors.New("mqtt client not enable")
	}
	return nil
}
