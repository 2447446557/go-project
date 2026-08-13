package api

import (
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"messier/app/service"
)

type guardBase struct {
	SystemBase
}

var GuardBase = new(guardBase)

func (t guardBase) GetDeviceCount(r *ghttp.Request) {
	ret, err := service.GetDeviceCount()
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": ret, "msg": "ok"})
}

func (t guardBase) GetCommCount(r *ghttp.Request) {
	ret, err := service.GetCommCount()
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": ret, "msg": "ok"})
}
