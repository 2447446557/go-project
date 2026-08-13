package api

import (
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type guardControlMapping struct {
	SystemBase
}

var GuardControlMapping = new(guardControlMapping)

// GetList 获取控制映射列表
// @Summary 获取控制映射列表
// @Description 获取控制映射列表
// @X-module  {"name":"guard"}
// @Tags control,mapping
// @Accept json
// @Product json
// @Param serviceId query int false "服务ID"
// @Param nodeId query int false "节点ID"
// @Param field query string false "控制字段"
// @Param type query string false "控制类型"
// @Param status query int false "状态"
// @Param pageNum query int false "页码"
// @Param pageSize query int false "页大小"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/control/mapping/list [get]
func (t guardControlMapping) GetList(r *ghttp.Request) {
	var req *model.GuardControlMappingSearchReq
	if err := r.Parse(&req); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	total, page, list, err := service.SelectControlMappingListByPage(req)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{
		"total": total,
		"page":  page,
		"list":  list,
	})
}

// GetById 根据ID获取控制映射
// @Summary 根据ID获取控制映射
// @Description 根据ID获取控制映射
// @X-module  {"name":"guard"}
// @Tags control,mapping
// @Accept json
// @Product json
// @Param id path int true "控制映射ID"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/control/mapping/{id} [get]
func (t guardControlMapping) GetById(r *ghttp.Request) {
	id := r.GetInt("id")
	if id <= 0 {
		t.FailJsonExit(r, "ID不能为空")
	}

	mapping, err := service.GetControlMappingById(id)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, mapping)
}

// Add 添加控制映射
// @Summary 添加控制映射
// @Description 添加控制映射
// @X-module  {"name":"guard"}
// @Tags control,mapping
// @Accept json
// @Product json
// @Param data body model.GuardControlMappingAddReq true "控制映射信息"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/control/mapping [post]
func (t guardControlMapping) Add(r *ghttp.Request) {
	var req *model.GuardControlMappingAddReq
	if err := r.Parse(&req); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	// 设置默认状态
	if req.Status == 0 {
		req.Status = 1
	}

	result, err := service.AddControlMapping(req)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"id": result})
}

// Update 更新控制映射
// @Summary 更新控制映射
// @Description 更新控制映射
// @X-module  {"name":"guard"}
// @Tags control,mapping
// @Accept json
// @Product json
// @Param id path int true "控制映射ID"
// @Param data body model.GuardControlMappingModifyReq true "控制映射信息"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/control/mapping/{id} [put]
func (t guardControlMapping) Update(r *ghttp.Request) {
	id := r.GetInt("id")
	if id <= 0 {
		t.FailJsonExit(r, "ID不能为空")
	}

	var req *model.GuardControlMappingModifyReq
	if err := r.Parse(&req); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	req.Id = id

	result, err := service.UpdateControlMapping(id, req)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"affected": result})
}

// Delete 删除控制映射
// @Summary 删除控制映射
// @Description 删除控制映射
// @X-module  {"name":"guard"}
// @Tags control,mapping
// @Accept json
// @Product json
// @Param id path int true "控制映射ID"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/control/mapping/{id} [delete]
func (t guardControlMapping) Delete(r *ghttp.Request) {
	id := r.GetInt("id")
	if id <= 0 {
		t.FailJsonExit(r, "ID不能为空")
	}

	result, err := service.DeleteControlMapping(id)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"affected": result})
}

// SetStatus 设置控制映射状态
// @Summary 设置控制映射状态
// @Description 设置控制映射状态
// @X-module  {"name":"guard"}
// @Tags control,mapping
// @Accept json
// @Product json
// @Param data body model.GuardControlMappingStatusReq true "状态信息"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/control/mapping/status [put]
func (t guardControlMapping) SetStatus(r *ghttp.Request) {
	var req *model.GuardControlMappingStatusReq
	if err := r.Parse(&req); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}

	result, err := service.SetControlMappingStatus(req.Id, req.Status)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"affected": result})
}

// GetListByServiceId 根据服务ID获取控制映射列表
// @Summary 根据服务ID获取控制映射列表
// @Description 根据服务ID获取控制映射列表
// @X-module  {"name":"guard"}
// @Tags control,mapping
// @Accept json
// @Product json
// @Param serviceId path int true "服务ID"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/control/mapping/service/{serviceId} [get]
func (t guardControlMapping) GetListByServiceId(r *ghttp.Request) {
	serviceId := r.GetInt("serviceId")
	if serviceId <= 0 {
		t.FailJsonExit(r, "服务ID不能为空")
	}

	list, err := service.GetControlMappingList(serviceId)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, list)
}
