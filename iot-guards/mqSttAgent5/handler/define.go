package handler

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

type MqttConfig struct {
	IsMqtt       int      `json:"enable"` //是否启用mqtt
	Broker       string   //服务器地址
	ClientID     string   //客户端id
	DataTopic    []string //数据主题
	ClientCount  int      //客户端数量
	NsqEnable    bool     //是否启用nsq转发
	LatestEnable bool     //是否启用latest存储
	UserName     string   //用户名
	Password     string   //密码
}

func (c *MqttConfig) IsDisableMqtt() bool {
	return c.IsMqtt == 0
}

var Interval int

func InitConfig() {
	cfg, err := g.Cfg().Get(ctx, "mqtt")
	if err != nil {
		glog.Error(ctx, "获取mqtt配置文件出错, err: ", err)
	}

	err = cfg.Scan(&MqttConfigInfo)
	if err != nil {
		glog.Error(ctx, "mqtt配置参数解析出错, err: ", err)
	}

	interval, err := g.Cfg().Get(ctx, "interval")
	if err != nil {
		glog.Error(ctx, "获取 interval 配置出错, err: ", err)
	}
	Interval = interval.Int()
	InitProject(ctx)
}
