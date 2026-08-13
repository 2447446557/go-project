package api

import (
	"messier/app/define"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

type device struct {
	SystemBase
}

var Device = new(device)

func (t device) Control(r *ghttp.Request) {
	var data *define.Control

	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.DeviceControl(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, g.Map{"data": nil, "msg": "ok"})
}
