package energy

import (
	"context"
	"dirac/internal/controller/energy"

	"github.com/gogf/gf/v2/net/ghttp"
)

type readRouter struct{}

var ReadRouter = new(readRouter)

func (router *readRouter) BindController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/read", func(group *ghttp.RouterGroup) {
		group.POST("/", energy.Read().CreateMeterRead)
		group.DELETE("/", energy.Read().DeleteMeterRead)
		group.PUT("/", energy.Read().UpdateMeterRead)
	})
}
