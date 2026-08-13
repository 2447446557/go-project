package main

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"usrAgent/equipment"
	"usrAgent/mqtt"
	"usrAgent/xkjh"
)

// 借助有人串口服务器的数据透传来抄读电表的数据

func main() {
	ctx := gctx.New()
	glog.SetDefaultLogger(g.Log())
	// 1 初始化设备表
	equipment.GetEquipment(ctx)

	// 2 mqtt初始化
	mqtt.Init(ctx)
	// 3 主动采集数据
	xkjh.Init(ctx)
}
