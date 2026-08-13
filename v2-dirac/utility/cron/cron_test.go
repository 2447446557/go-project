package cron

import (
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"testing"
)

//func TestInit(t *testing.T) {
//	cmd.BaseInit(context.TODO())
//	type args struct {
//		ctx context.Context
//	}
//	tests := []struct {
//		name string
//		args args
//	}{
//		{},
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			Init(tt.args.ctx)
//		})
//	}
//
//	var wg sync.WaitGroup
//	wg.Add(1)
//	wg.Wait()
//}
//
//func Test_doBusiness(t *testing.T) {
//	cmd.BaseInit(context.TODO())
//	type args struct {
//		ctx context.Context
//	}
//	tests := []struct {
//		name string
//		args args
//	}{
//		{},
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			doBusiness(tt.args.ctx, gtime.Now().StartOfMonth(), gtime.Now())
//		})
//	}
//}

func Test_TransformerLoad(t *testing.T) {
	type Device struct {
		transformer string
		capacity    int
		k           float64
		meter       []string
	}
	type TransformerLoad struct {
		cron   string
		device []Device
	}
	var transformerLoad TransformerLoad
	conf, err := g.Cfg().Get(context.TODO(), "transformerLoad")
	if err != nil {
		t.Error("conf err: ", err)
	}
	t.Log("conf: ", conf)
	//{"cron":"1m","device":[{"capacity":800,"k":1,"meter":["1","2"],"transformer":"11"},{"capacity":800,"k":1,"meter":["1","2"],"transformer":"22"}]}
	confStr := gjson.New(conf)
	transformerLoad.cron = confStr.Get("cron").String()
	for _, v := range confStr.GetJsons("device") {
		transformerLoad.device = append(transformerLoad.device, Device{
			transformer: v.Get("transformer").String(),
			capacity:    v.Get("capacity").Int(),
			k:           v.Get("k").Float64(),
			meter:       v.Get("meter").Strings(),
		})
	}

	glog.Info(context.TODO(), "transformerLoad: ", transformerLoad)
}
