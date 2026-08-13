package api

import (
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"messier/app/define"
	"messier/app/service"
)

type dataLost struct {
	SystemBase
}

var DataLost = new(dataLost)

func (t dataLost) GetLostData(r *ghttp.Request) {
	var data *define.ListReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	res, err := service.Lost.GetLostData(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t dataLost) SendLostData(r *ghttp.Request) {
	var data *define.DealReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.Lost.SendLostData(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "上报数据成功")
}

func (t dataLost) DelLostData(r *ghttp.Request) {
	var data *define.DealReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.Lost.DelLostData(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "删除数据成功")
}
