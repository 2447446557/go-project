package mqtt

import (
	mqtt5 "baiqingenergy.com/bqComponent/bq-mq/mqtt5"
	"context"
	"github.com/eclipse/paho.golang/paho"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"time"
)

type ClientCfg struct {
	ClientId  string   `json:"clientId"`
	ProjectId []string `json:"projectId"`
	Url       string   `json:"url"`
	User      string   `json:"user"`
	Password  string   `json:"password"`
	Topic     []string `json:"topic"`
	Chan      chan paho.PublishReceived
	Client    *mqtt5.Client
}

var ClientMap map[string]*ClientCfg

func Init(ctx context.Context) {
	cfg, err := g.Cfg().Get(ctx, "mqttClient")
	if err != nil {
		glog.Error(ctx, "获取 mqttClient 配置错误")
		return
	}

	err = cfg.Scan(&ClientMap)
	if err != nil {
		glog.Error(ctx, "mqttClient 配置解析错误")
		return
	}
	for key, client := range ClientMap {
		if len(client.ProjectId) > 0 {
			getProjectTopic(key)
		}
	}
	for k := range ClientMap {
		go initBroker(ctx, k)
		time.Sleep(1 * time.Second)
	}
	dataForwarding(ctx)
}
