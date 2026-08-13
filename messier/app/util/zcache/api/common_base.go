package api

import (
	"messier/app/util/response"

	"github.com/gogf/gf/net/ghttp"
)

type CommonBase struct{}

// SusJson 成功的返回
func (c *CommonBase) SusJson(isExit bool, r *ghttp.Request, msg string, data ...interface{}) {
	response.SusJson(isExit, r, msg, data...)
}

// FailJson 失败的返回
func (c *CommonBase) FailJson(isExit bool, r *ghttp.Request, msg string, data ...interface{}) {
	response.FailJson(isExit, r, msg, data...)
}

// FailJsonExit 失败中断返回
func (c *CommonBase) FailJsonExit(r *ghttp.Request, msg string) {
	c.FailJson(true, r, msg)
}

// SusJsonExit 成功中断返回
func (c *CommonBase) SusJsonExit(r *ghttp.Request, data ...interface{}) {
	var message string
	switch r.Request.Method {
	case "GET":
		message = "查询成功"
	case "POST":
		message = "新增成功"
	case "PUT":
		message = "修改成功"
	case "DELETE":
		message = "删除成功"
	}
	c.SusJson(true, r, message, data...)
}

// JsonExit 输出json并中断
func (c *CommonBase) JsonExit(r *ghttp.Request, code int, msg string, data ...interface{}) {
	response.JsonExit(r, code, msg, data...)
}

func (c *CommonBase) SusFileExit(r *ghttp.Request, fileName string) {
	response.FileExit(r, fileName)
}
