package auth

import (
	"context"

	"baiqingenergy.com/bq/bq-base/controller/system/auth"
	"github.com/gogf/gf/v2/net/ghttp"
)

var R = new(Router)

type Router struct{}

func (router *Router) BindController(ctx context.Context, group *ghttp.RouterGroup) {

	group.Group("/", func(group *ghttp.RouterGroup) {
		group.Group("/captcha", func(group *ghttp.RouterGroup) {
			group.GET("/", auth.Captcha().GetCaptcha)
			group.POST("/", auth.Captcha().CheckCaptcha)
		})
		group.Bind(auth.Auth.Login)
	})
}
