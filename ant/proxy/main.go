package main

import (
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"proxy/mqtt"
)

func main() {
	ctx := gctx.GetInitCtx()
	// 配置日志信息
	glog.SetDefaultLogger(g.Log())
	// mqtt 初始化
	mqtt.Init(ctx)
}
