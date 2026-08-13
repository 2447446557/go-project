package strategy

import (
	"context"
	"dirac/internal/controller/strategy"

	"github.com/gogf/gf/v2/net/ghttp"
)

type strategyRouter struct{}

var StrategyRouter = new(strategyRouter)

func (router *strategyRouter) BindController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/strategy", func(group *ghttp.RouterGroup) {
		group.POST("/", strategy.Strategy().StrategySetNew)
		group.POST("/old", strategy.Strategy().StrategySet)
		group.DELETE("/", strategy.Strategy().StrategyDelete)
		group.POST("/status", strategy.Strategy().StrategyStatus)
		group.POST("/device", strategy.Strategy().StrategyDevice)
	})
}
