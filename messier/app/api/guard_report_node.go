package api

import (
	"fmt"
	"messier/app/define"
	"messier/app/service"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type reportNode struct {
	SystemBase
}

var ReportNode = new(reportNode)

func (t reportNode) GetDeviceNodeByReportId(r *ghttp.Request) {
	var req *define.ReportId
	//获取参数
	if err := r.Parse(&req); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	ret, err := service.GetDeviceNodeByReportId(req)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, ret)
}

func (t reportNode) ReportBindDeviceNode(r *ghttp.Request) {
	var data *define.ReportBindDeviceNodeRes
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.ReportBindDeviceNode(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, fmt.Sprintf("成功"))
}

func (t reportNode) GetReportNodeStatus(r *ghttp.Request) {
	var data *define.ReportId
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	ret, err := service.GetReportNodeStatus(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, ret)
}

func (t reportNode) GetReportNodeList(r *ghttp.Request) {
	var data *define.GetReportNodeListReq
	//获取参数
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	ret, err := service.GetReportNodeList(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, ret)
}
