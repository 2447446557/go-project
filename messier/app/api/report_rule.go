package api

import (
	"messier/app/model"

	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

type reportRule struct {
	SystemBase
}

var ReportRule = new(reportRule)

func (t reportRule) AddReportRule(r *ghttp.Request) {
	var data *model.RuleAddReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.AddRule(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "添加上报规则成功")
}

func (t reportRule) UpdateReportRule(r *ghttp.Request) {
	var data *model.RuleEditReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.UpdateRule(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "更新上报规则成功")
}

func (t reportRule) DeleteReportRule(r *ghttp.Request) {
	var data *model.RuleIdReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.DeleteRule(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, "删除上报规则成功")
}

func (t reportRule) GetRuleList(r *ghttp.Request) {
	res, err := service.GetRuleList()
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

// DeviceList 可关联的设备列表
func (t reportRule) DeviceList(r *ghttp.Request) {
	var data *model.RuleIdReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	res, err := service.GetDeviceList(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

// IncludesDevice 规则关联设备
func (t reportRule) IncludesDevice(r *ghttp.Request) {
	var data *model.IncludeDeviceReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.IncludeDevice(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "上报规则关联设备成功")
}

// ReportRuleStatus 上报状态 0关闭，1开启
func (t reportRule) ReportRuleStatus(r *ghttp.Request) {
	var data *model.RuleStatusReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.Error())
	}
	err := service.RuleStatus(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "上报规则状态修改成功")
}
