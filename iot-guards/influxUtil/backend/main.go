package main

import (
	"influxUtil/internal/cmd/base"
	_ "influxUtil/internal/packed"
	"influxUtil/utility"

	"github.com/gogf/gf/v2/os/gctx"

	"influxUtil/internal/cmd"
)

func main() {
	ctx := gctx.GetInitCtx()
	base.BaseInit(ctx)
	utility.Init(ctx)
	cmd.Main.Run(ctx)
}
