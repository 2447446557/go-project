package alarm

import (
	"context"
	"dirac/internal/controller/alarm"
	"github.com/gogf/gf/v2/net/ghttp"
)

type alarmRouter struct{}

var AlarmRouter = new(alarmRouter)

func (router *alarmRouter) BindController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/alarm", func(group *ghttp.RouterGroup) {

		group.POST("/rule", alarm.AlarmRule().AlarmRuleSet)
		group.DELETE("/rule", alarm.AlarmRule().AlarmRuleDelete)
	})
}
func (router *alarmRouter) BindNoJWTController(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/alarm", func(group *ghttp.RouterGroup) {
		group.POST("/submitAlert", alarm.AlarmRule().SubmitAlert)
	})
}
