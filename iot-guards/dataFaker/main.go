package main

import (
	"dataFaker/api/channel"
	"dataFaker/api/equipment"
	"dataFaker/api/faker"
	"dataFaker/api/iot"
	"dataFaker/utils/tools"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/os/gcfg"
	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// const SAVEDATA = false

var step = tools.NewStep()

func main() {
	log.SetFlags(log.F_TIME_DATE | log.F_TIME_MILLI | log.F_FILE_SHORT)
	logLevel := gcfg.Instance().GetString("log")
	log.SetLevelStr(logLevel)

	s := g.Server()
	s.Use(ghttp.MiddlewareHandlerResponse)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Bind(
			//URI: /iot，GET请求
			//显示支持的channel类型及字段定义
			new(iot.Iot),

			//URI: /query，POST请求
			//提交sql，返回假数据（随机值）
			new(faker.Faker),
			//URI：/sim，POST请求
			//提交sql，返回模拟数据（基于某种规则的演示值）
			new(equipment.Equipment),
		)
	})

	s.Group("/", func(group *ghttp.RouterGroup) {
		group.GET("/channel", channel.ShowLabel)
		group.GET("/table", channel.ShowLabelNew)
		group.GET("/exportChannel", channel.GetLabel)

	})
	s.SetPort(9980)
	s.Run()
	return
}
