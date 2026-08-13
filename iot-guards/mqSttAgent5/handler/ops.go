package handler

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

var OpsCfg Ops

type Ops struct {
	Enable bool
	Code   map[string]string
}

func InitOps(ctx context.Context) {
	cfg, err := g.Cfg().Get(ctx, "ops")
	if err != nil {
		glog.Error(ctx)
	}
	enable := false

	ops := cfg.MapStrVar()

	if ops["enable"].Int() == 1 {
		enable = true
	}

	OpsCfg = Ops{
		Enable: enable,
		Code:   ops["code"].MapStrStr(),
	}
}
