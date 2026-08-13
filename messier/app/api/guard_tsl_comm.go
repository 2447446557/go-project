package api

import (
	"messier/app/define"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type tslComm struct {
	SystemBase
}

var TslComm = new(tslComm)

func (t tslComm) GetCommInterface(r *ghttp.Request) {
	var data *define.Status
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	res, err := service.GetCommInterface(data)
	if err != nil {
		t.FailJsonExit(r, "获取通讯接口失败")
	}

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t tslComm) AddCommInterface(r *ghttp.Request) {
	var data *define.AddCommInterface
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.AddCommInterface(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "新增通讯接口成功")
}

func (t tslComm) ModifyCommInterface(r *ghttp.Request) {
	var data *define.ModifyCommInterface
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.ModifyCommInterface(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "修改通讯接口成功")
}

func (t tslComm) DeleteCommInterface(r *ghttp.Request) {
	var data *define.DeleteCommInterface
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.DeleteCommInterface(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "删除通讯接口成功")
}

func (t tslComm) GetCommType(r *ghttp.Request) {
	ret := service.GetCommType()
	t.SusJsonExit(r, g.Map{"data": ret, "msg": "ok"})
}

func (t tslComm) SetCommInterfaceStatus(r *ghttp.Request) {
	var data *define.SetCommInterfaceStatus
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.SetCommInterfaceStatus(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "设置通讯接口成功")
}
