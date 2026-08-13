package api

import (
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type guardService struct {
	SystemBase
}

var GuardService = new(guardService)

// GetServiceList
// @Summary 获取服务列表
// @Description 分页获取服务列表
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Produce json
// @Param data body model.GuardServiceSearchReq true "查询参数"
// @Success 0 {object} response.Response{data=object} "成功返回"
// @Router /api/v1/guard/service/list [GET]
func (s *guardService) GetServiceList(r *ghttp.Request) {
	var req *model.GuardServiceSearchReq
	if err := r.Parse(&req); err != nil {
		s.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	total, page, list, err := service.GuardService.SelectListByPage(req)
	if err != nil {
		s.FailJsonExit(r, err.Error())
	}
	s.SusJsonExit(r, g.Map{
		"total": total,
		"page":  page,
		"list":  list,
	})
}

// AddService
// @Summary 添加服务
// @Description 添加新的服务
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Product json
// @Param data body model.GuardServiceAddReq true "服务信息"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/service [POST]
func (s *guardService) AddService(r *ghttp.Request) {
	var req *model.GuardServiceAddReq
	if err := r.Parse(&req); err != nil {
		s.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.GuardService.AddService(req)
	if err != nil {
		s.FailJsonExit(r, err.Error())
	}
	s.SusJsonExit(r, "添加服务成功")
}

// ModifyService
// @Summary 修改服务
// @Description 修改服务信息
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Product json
// @Param data body model.GuardServiceModifyReq true "服务信息"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/service [PUT]
func (s *guardService) ModifyService(r *ghttp.Request) {
	var req *model.GuardServiceModifyReq
	if err := r.Parse(&req); err != nil {
		s.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.GuardService.ModifyService(req)
	if err != nil {
		s.FailJsonExit(r, err.Error())
	}
	s.SusJsonExit(r, "修改服务成功")
}

// DeleteService
// @Summary 删除服务
// @Description 删除服务
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Product json
// @Param data body model.GuardServiceDeleteReq true "服务ID"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/service [DELETE]
func (s *guardService) DeleteService(r *ghttp.Request) {
	var req *model.GuardServiceDeleteReq
	if err := r.Parse(&req); err != nil {
		s.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.GuardService.DeleteService(req)
	if err != nil {
		s.FailJsonExit(r, err.Error())
	}
	s.SusJsonExit(r, "删除服务成功")
}

// SetServiceStatus
// @Summary 设置服务状态
// @Description 启用或停用服务
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Product json
// @Param data body model.GuardServiceStatusReq true "服务状态"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/service/status [PUT]
func (s *guardService) SetServiceStatus(r *ghttp.Request) {
	var req *model.GuardServiceStatusReq
	if err := r.Parse(&req); err != nil {
		s.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.GuardService.SetServiceStatus(req)
	if err != nil {
		s.FailJsonExit(r, err.Error())
	}
	statusText := "启用"
	if req.Status == 2 {
		statusText = "停用"
	}
	s.SusJsonExit(r, statusText+"服务成功")
}

// GetServiceById
// @Summary 获取服务详情
// @Description 根据ID获取服务详情
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Product json
// @Param id query int true "服务ID"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/service [GET]
func (s *guardService) GetServiceById(r *ghttp.Request) {
	id := r.GetInt("id")
	if id <= 0 {
		s.FailJsonExit(r, "服务ID不能为空")
	}
	service, err := service.GuardService.GetServiceById(id)
	if err != nil {
		s.FailJsonExit(r, err.Error())
	}
	s.SusJsonExit(r, service)
}

// GetAllServices
// @Summary 获取所有服务
// @Description 获取所有服务列表
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Product json
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/service/all [GET]
func (s *guardService) GetAllServices(r *ghttp.Request) {
	services, err := service.GuardService.GetAllServices()
	if err != nil {
		s.FailJsonExit(r, err.Error())
	}
	s.SusJsonExit(r, services)
}

// GetServiceTypes
// @Summary 获取服务类型列表
// @Description 获取支持的服务类型
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Product json
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/service/types [GET]
func (s *guardService) GetServiceTypes(r *ghttp.Request) {
	types := []g.Map{
		{"value": "modbusTcp", "label": "ModbusTCP"},
	}
	s.SusJsonExit(r, types)
}
