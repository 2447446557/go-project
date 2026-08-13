package api

import (
	"messier/app/define"
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

type tslInterface struct {
	SystemBase
}

var TslInterface = new(tslInterface)

func (t tslInterface) AddInterface(r *ghttp.Request) {
	var data *model.GuardCollection
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	if data.CommName == "" {
		t.FailJsonExit(r, "通讯接口必须存在")
	}
	if data.CollName == "" {
		t.FailJsonExit(r, "采集接口必须存在")
	}

	err := service.AddInterface(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "新增采集接口成功")
}

func (t tslInterface) ModifyInterface(r *ghttp.Request) {
	var data *model.GuardCollection
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.ModifyInterface(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "修改采集接口成功")
}

func (t tslInterface) DeleteInterface(r *ghttp.Request) {
	var data *define.ID
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.DeleteInterface(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "删除采集接口成功")
}

func (t tslInterface) GetInterfaceInfo(r *ghttp.Request) {
	var data *define.ID
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}

	res, err := service.GetInterfaceInfo(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t tslInterface) GetAllInterfaceInfo(r *ghttp.Request) {
	var data *define.Status
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	res, err := service.GetAllInterfaceInfo(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t tslInterface) SendDirectDataToCollInterface(r *ghttp.Request) {
	var data *define.ServiceInfo
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}

	res, err := service.SendDirectDataToCollInterface(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})

}

func (t tslInterface) SetInterfaceStatus(r *ghttp.Request) {
	var data *define.SetInterfaceStatus
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.SetInterfaceStatus(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "启停采集接口成功")
}
