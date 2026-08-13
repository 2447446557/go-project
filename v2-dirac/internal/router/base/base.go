package base

import (
	"context"
	"dirac/internal/controller/base"
	"github.com/gogf/gf/v2/net/ghttp"
)

var R = new(Router)

type Router struct{}

func (router *Router) BindController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/base", func(group *ghttp.RouterGroup) {
		group.Group("/manufacturer", func(group *ghttp.RouterGroup) {
			group.GET("/list", base.Manufacturer().GetManufacturer)
		})

		group.Group("/device", func(group *ghttp.RouterGroup) {
			group.GET("/register/template", base.Device().GetRegisterTemplate)
			group.POST("/register", base.Device().RegisterDevice)
			group.PUT("/install", base.Device().InstallDevice)
			group.POST("/frequency", base.Device().UpdateFrequency)
			group.DELETE("/uninstall", base.Device().DeleteDevice)
			group.POST("/control/one", base.Device().DeviceControlOne)
			group.POST("/control/batch", base.Device().DeviceControlBatch)
		})
		group.Group("/sun", func(group *ghttp.RouterGroup) {
			group.GET("/", base.Sunrise().GetSunProject)
		})
	})
}
