package cron

import (
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

type Cfg struct {
	Express string
}

var C *Cfg

func InitCfg(ctx context.Context) {
	v, err := g.Cfg().Get(ctx, "cron.express")
	if err != nil {
		glog.Errorf(ctx, "init config failed,err:%v", err)
	}
	var express = "1 0,5,10,15,20,25,30,35,40,45,50,55 * * * *"
	if v != nil {
		express = v.String()
	}
	C = &Cfg{
		Express: express,
	}
	InitTransformerCfg(ctx)
	InitCqCfg(ctx)
}

type Device struct {
	Transformer string
	Capacity    float64
	Meter       []string
}
type TransformerLoad struct {
	Cron   string
	Device []Device
}

var transformerLoad TransformerLoad

func InitTransformerCfg(ctx context.Context) {

	conf, err := g.Cfg().Get(context.TODO(), "transformerLoad")
	if err != nil {
		glog.Error(ctx, "InitTransformerCfg err: ", err)
	}
	glog.Debug(ctx, "InitTransformerCfg: ", conf)
	confStr := gjson.New(conf)
	transformerLoad.Cron = confStr.Get("cron").String()
	for _, v := range confStr.GetJsons("device") {
		transformerLoad.Device = append(transformerLoad.Device, Device{
			Transformer: v.Get("transformer").String(),
			Capacity:    v.Get("capacity").Float64(),
			Meter:       v.Get("meter").Strings(),
		})
	}
}
