package api

import (
	"messier/app/define"
	"messier/app/service"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type tslNodeVerify struct {
	SystemBase
}

var TslNodeVerify = new(tslNodeVerify)

func (t tslNodeVerify) GetNodeVerify(r *ghttp.Request) {
	var data *define.GetNodeVerify
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	res, err := service.GetNodeVerify(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, res)
}

func (t tslNodeVerify) CreateNodeVerify(r *ghttp.Request) {
	var data *define.UpdateNodeVerify
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.CreateNodeVerify(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "更新成功")
}
