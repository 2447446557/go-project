package router

import (
	"context"
	"dirac/internal/router/alarm"
	"dirac/internal/router/auth"
	"dirac/internal/router/base"
	"dirac/internal/router/debug"
	"dirac/internal/router/energy"
	"dirac/internal/router/flow"
	"dirac/internal/router/strategy"

	baseAuth "baiqingenergy.com/bq/bq-base/controller/system/auth"

	"baiqingenergy.com/bq/bq-base/service/middleware"
	"github.com/gogf/gf/v2/net/ghttp"
)

var R = new(Router)

type Router struct{}

func (router *Router) BindController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("", func(group *ghttp.RouterGroup) {
		group.Group("/api/v1", func(group *ghttp.RouterGroup) {
			alarm.AlarmRouter.BindNoJWTController(ctx, group)
			auth.R.BindController(ctx, group)

			group.Middleware(baseAuth.GToken().Middleware)
			group.Middleware(middleware.Middleware().Ctx)

			energy.ReadRouter.BindController(ctx, group)
			base.R.BindController(ctx, group)
			flow.FlowRouter.BindController(ctx, group)
			alarm.AlarmRouter.BindController(ctx, group)
			strategy.StrategyRouter.BindController(ctx, group)
		})
		debug.DebugRouter.BindNoJWTController(ctx, group)
	})
}
