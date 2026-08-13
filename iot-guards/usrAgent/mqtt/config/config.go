package config

import (
	mqtt31 "baiqingenergy.com/bqComponent/bq-mq/mqtt3.1"
	"context"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

type Config struct {
	Enable       bool                `yaml:"enable"`   //是否启用mqtt
	Broker       string              `yaml:"broker"`   //服务器地址
	ClientID     string              `yaml:"clientID"` //客户端id
	Flag         string              `yaml:"flag"`     // 命令标识
	F            mqtt.MessageHandler `yaml:"-"`
	Subscription []string            `yaml:"subscription"`
	Cron         string              `yaml:"cron"` // cron表达式
}

type Param struct {
	Cmd   string
	Value interface{}
}
type Message struct {
	UserId    int
	GateWay   string
	ChannelId string
	Port      string
	System    string
	Param     []*Param `json:"param"`
}

func (c *Config) IsDisableMqtt() bool {
	return !c.Enable
}

func GetConfig(ctx context.Context, pattern string) *Config {
	c, err := g.Cfg().Get(ctx, pattern)
	if err != nil {
		glog.Errorf(ctx, "get config mqtt:%v", err)
	}
	mqConf := Config{}
	_ = c.Scan(&mqConf)

	return &mqConf
}

// New init mqtt customer
func New(ctx context.Context, conf *Config) *mqtt31.Client {
	//未启用mqtt功能
	if !conf.Enable {
		glog.Debugf(ctx, "mqtt function not config")
		return nil
	}

	// 1 配置初始化
	cfg := &mqtt31.Config{
		ServerURL:         conf.Broker,
		ClientID:          conf.ClientID,
		Qos:               1,
		KeepAlive:         60,
		ConnectRetryDelay: 3,
		SubTopic:          conf.Subscription,
		F:                 conf.F,
	}

	c, err := mqtt31.InitConfig(ctx, cfg)
	if err != nil {
		glog.Error(ctx, err.Error())
		return nil
	}
	return c
}
