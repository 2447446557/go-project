package api

import (
	"messier/app/define"
	"messier/app/service"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type notifyData struct {
	SystemBase
}

var NotifyData = new(notifyData)

// List 任务列表
func (c *notifyData) List(r *ghttp.Request) {
	var req *define.SysNotifySearchReq
	//获取参数
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	ret, err := service.SysNotify.NotifyList(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, ret)
}

func (c *notifyData) Add(r *ghttp.Request) {
	var req *define.AddNoticeSetting
	//获取参数
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.SysNotify.AddNotifySetting(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "任务添加成功")
}

func (c *notifyData) Get(r *ghttp.Request) {
	id := r.GetInt64("id")
	ret, err := service.SysNotify.GetNotifyById(id)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, ret)
}

func (c *notifyData) Edit(r *ghttp.Request) {
	var req *define.EditNoticeSetting
	//获取参数
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}

	err := service.SysNotify.EditNotifySetting(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "修改成功")
}

// Delete 删除
func (c *notifyData) Delete(r *ghttp.Request) {
	ids := r.GetInts("ids")
	err := service.SysNotify.DeleteNotifyByIds(ids)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "删除成功")
}

func (c *notifyData) SetStatus(r *ghttp.Request) {
	var req *define.SetNotifyStatus
	//获取参数
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}

	err := service.SysNotify.SetNotifySettingStatus(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "启停设置成功成功")
}
