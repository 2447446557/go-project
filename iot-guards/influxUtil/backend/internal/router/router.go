package router

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"influxUtil/internal/controller/iflux"
)

var R = new(Router)

type Router struct{}

func (router *Router) BindController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Middleware(ghttp.MiddlewareCORS)
	group.Middleware(ghttp.MiddlewareHandlerResponse)
	group.GET("/influx/status/real-time", iflux.GetRealTimeStatus)
	group.GET("/influx/gateway", iflux.GetGatewayList)
	group.POST("/influx/status/refresh", iflux.Refresh)
	group.POST("/influx/insert", iflux.Insert)
	group.GET("/influx/get", iflux.Get)
}
