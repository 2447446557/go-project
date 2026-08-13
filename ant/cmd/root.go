package cmd

import (
	"context"
	"github.com/gogf/gf/v2/os/gcmd"
)

var rootCmd = &gcmd.Command{
	Name:  "ant",
	Brief: "baiqing mqtt broker", // 子命令的简单说明，务必简短，因为会出现在其上级命令的help结果中，过长会导致换行、不美观，此外还会出现在自动补全时，过长容易影响视线
	Description: `柏清能源 mqtt broker 服务程序
	按端口配置服务驻守进程`,
}

func Execute(ctx context.Context) {
	initVersion()
	initMqttServe()
	rootCmd.Run(ctx)
}
