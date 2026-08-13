package xkjh

// 新科聚合红外抄表

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"time"
	"usrAgent/equipment"
	"usrAgent/mqtt/local"
	"usrAgent/xkjh/parse"
	"usrAgent/xkjh/query"
	"usrAgent/xkjh/tools"
)

const DefaultInterval = 10

var DataTopic = "usr/wego/send"

func Init(ctx context.Context) {
	query.InitTimingDataAcquisition()
	initDataTopic(ctx)

	interval := getInterval(ctx)
	go parse.Response(ctx)
	for {
		for _, e := range equipment.EqList {
			go doExec(ctx, e)
		}
		time.Sleep(time.Duration(interval) * time.Second)
	}

}

func initDataTopic(ctx context.Context) {
	dataTopic, _ := g.Cfg().Get(ctx, "mqtt.send")
	if dataTopic != nil {
		DataTopic = dataTopic.String()
	}
}

func getInterval(ctx context.Context) int {
	interval := DefaultInterval
	cfgInter, err := g.Cfg().Get(ctx, "interval")
	if err != nil {
		glog.Errorf(ctx, "get config interval:%v", err)
	}
	if cfgInter != nil {
		interval = cfgInter.Int()
	}

	return interval
}

func doExec(ctx context.Context, e *equipment.Equipment) {
	// 定时发送想要的指令，并采集
	for _, query := range query.Q {
		data := []byte{0x68}
		data = append(data, []byte{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}...)
		data = append(data, 0x68, 0x11, 0x04)
		data = append(data, query.Flag...)
		data = append(data, tools.GetCrc(data))
		data = append(data, 0x16)
		// 发送到指定的有人串口mqtt服务
		err := local.Send(fmt.Sprintf("%v/%v", DataTopic, e.UsrFlag), data)
		if err != nil {
			glog.Errorf(ctx, "mqtt send:%v", err)
		}
		time.Sleep(1 * time.Second)
	}
}
