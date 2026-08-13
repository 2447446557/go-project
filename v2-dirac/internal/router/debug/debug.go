package debug

import (
	"context"
	"dirac/internal/controller/debug"
	"github.com/gogf/gf/v2/net/ghttp"
)

type debugRouter struct{}

var DebugRouter = new(debugRouter)

func (router *debugRouter) BindNoJWTController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/debug", func(group *ghttp.RouterGroup) {
		group.GET("/influx/update", debug.D().UpdateInflux)
		group.GET("/control/result/resend", debug.D().ControlResultResend)
	})
}
