package main

import (
	"dataRecovery/handler"
	"dataRecovery/mqtt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
)

func main() {
	ctx := gctx.GetInitCtx()
	// 配置日志信息
	glog.SetDefaultLogger(g.Log())
	// mqtt 初始化
	mqtt.Init(ctx)
	// 数据处理
	handler.Init(ctx)
}
