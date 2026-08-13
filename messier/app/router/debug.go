package router

import (
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"messier/app/api"
)

func Debug() {
	g.Server().Group("/api/v1/debug", func(group *ghttp.RouterGroup) {
		group.GET("/control", api.Debug.Control)
	})
}
