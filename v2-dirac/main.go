package main

import (
	"dirac/api"
	_ "dirac/internal/packed"
	"dirac/utility/cron"
	"dirac/utility/message"
	"dirac/utility/mqtt"
	"dirac/utility/task"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/os/gctx"

	"dirac/internal/cmd"

	_ "dirac/internal/logic"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func main() {
	ctx := gctx.GetInitCtx()

	// 基础组件初始化
	cmd.BaseInit(ctx)

	// 更新Api文档
	go api.UpdateOpenAPIDoc()
	// 配置日志信息
	glog.SetDefaultLogger(g.Log())
	// 运行策略定时任务初始化
	task.Init(ctx)
	// 消息初始化
	message.Init(ctx)
	// mqttBroker 初始化
	mqtt.Init(ctx)
	// 定时任务初始化
	cron.Init(ctx)

	cmd.Main.Run(ctx)
}
