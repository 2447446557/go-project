package api

import (
	"messier/app/define"
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type tslNode struct {
	SystemBase
}

var TslNode = new(tslNode)

func (t tslNode) AddNode(r *ghttp.Request) {
	var data *model.TslNode
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.AddNode(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "新增设备节点成功")
}

func (t tslNode) ModifyNode(r *ghttp.Request) {
	var data *model.ModifyTslNode
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.ModifyNode(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "修改设备节点成功")
}

func (t tslNode) ModifyNodes(r *ghttp.Request) {
	var data *define.ModifyNodes
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	err := service.ModifyNodes(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "批量修改设备节点成功")
}

func (t tslNode) GetNode(r *ghttp.Request) {
	var data *define.GetNode
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	res, err := service.GetNode(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t tslNode) DeleteNode(r *ghttp.Request) {
	var data *define.DeleteNodes
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	err := service.DeleteNode(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "删除设备节点成功")
}

func (t tslNode) GetNodeVariableFromCache(r *ghttp.Request) {
	var data *define.GetNodeVariableFromCache
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	res, err := service.GetNodeVariableFromCache(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t tslNode) GetNodeHistoryVariableFromCache(r *ghttp.Request) {
	var data *define.GetNodeHistoryVariableFromCache
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	res, err := service.GetNodeHistoryVariableFromCache(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t tslNode) GetNodeReadVariable(r *ghttp.Request) {
	var data *define.GetNodeReadVariable
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	res, err := service.GetNodeReadVariable(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"data": res, "msg": "ok"})
}

func (t tslNode) InvokeService(r *ghttp.Request) {
	var data *define.InvokeService
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	err := service.InvokeService(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "调用设备节点成功")

}

func (t tslNode) Import(r *ghttp.Request) {
	var data *define.Import
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	err := service.Import(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "设备导入成功")
}

func (t tslNode) ModifyNodeStatus(r *ghttp.Request) {
	var data *model.ModifyTslNodeStatus
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.ModifyNodeStatus(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}
	t.SusJsonExit(r, "修改设备节点采集状态成功")
}
