package main

import (
	"ant/cmd"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
)

func main() {
	ctx := gctx.New()
	glog.SetDefaultLogger(g.Log())
	cmd.Execute(ctx)
}
