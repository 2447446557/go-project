package flow

import (
	"context"
	"dirac/internal/controller/flow"
	"github.com/gogf/gf/v2/net/ghttp"
)

type flowRouter struct{}

var FlowRouter = new(flowRouter)

func (router *flowRouter) BindController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/flow", func(group *ghttp.RouterGroup) {
		group.Group("/data", func(group *ghttp.RouterGroup) {
			group.POST("/new", flow.RealTimeData().CreateRealTimeData)
			group.POST("/manual-read", flow.RealTimeData().ManualReadData)
		})
	})
}
