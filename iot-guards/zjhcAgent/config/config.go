package config

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
)

type C struct {
	Port string `json:"port"`
	Cron string `json:"cron"`
}

var Config C

func Init(ctx context.Context) {
	get, err := g.Cfg().Get(ctx, "socket")
	if err != nil {
		return
	}
	get.Scan(&Config)
}
