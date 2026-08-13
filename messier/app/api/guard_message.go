package api

import (
	"messier/app/define"
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type sysGatewayLog struct {
	SystemBase
}

var SysGatewayLog = new(sysGatewayLog)

// List 日志列表
func (c *sysGatewayLog) List(r *ghttp.Request) {
	var req *define.GetMessage
	//获取参数
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	ret, err := service.GetMessage(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, ret)
}

// Clear 清空
func (c *sysGatewayLog) Clear(r *ghttp.Request) {
	err := service.ClearMessage()
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "清除成功")
}

// Add 新增网关日志
func (c *sysGatewayLog) Add(r *ghttp.Request) {
	var req *model.GuardMessageFailLog
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.MessageAdd(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "新增成功")
}
