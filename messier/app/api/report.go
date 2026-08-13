package api

import (
	"messier/app/define"
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

type report struct {
	SystemBase
}

var Report = new(report)

func (t report) GetReportList(r *ghttp.Request) {
	var data *define.Status
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	res, err := service.GetReportList(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t report) GetReportType(r *ghttp.Request) {
	res := service.GetReportType()

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t report) AddIotReport(r *ghttp.Request) {
	var data *model.ReportBase
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.AddIotReport(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "添加上报节点成功")
}

func (t report) DeleteIotReport(r *ghttp.Request) {
	var data *define.ID
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.DeleteIotReport(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "删除上报节点成功")
}

func (t report) UpdateIotReport(r *ghttp.Request) {
	var data *model.ReportBase
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.UpdateIotReport(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "更新上报节点成功")
}

func (t report) UpdateReportStatus(r *ghttp.Request) {
	var data *define.ReportStatus
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.UpdateReportStatus(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "更新上报节点状态成功")
}
