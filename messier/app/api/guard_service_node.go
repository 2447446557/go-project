package api

import (
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/net/ghttp"
)

// GetServiceMappingList
// @Summary 获取服务映射列表
// @Description 获取服务映射列表
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Produce json
// @Param serviceId path int true "服务ID"
// @Success 200 {object} response.Response{data=[]model.GuardServiceMapping} "成功返回"
// @Router /api/v1/guard/service/mapping/list [GET]
func (s *guardService) GetServiceMappingList(r *ghttp.Request) {
	serviceId := r.GetInt("serviceId")
	if serviceId <= 0 {
		s.FailJsonExit(r, "服务ID不能为空")
		return
	}

	mappings, err := service.GetServiceMappingListWithInfo(serviceId)
	if err != nil {
		s.FailJsonExit(r, err.Error())
		return
	}

	s.SusJsonExit(r, mappings)
}

// AddServiceMapping
// @Summary 添加服务映射
// @Description 添加服务映射
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Produce json
// @Param mapping body model.GuardServiceMappingReq true "映射信息"
// @Success 200 {object} response.Response{} "成功返回"
// @Router /api/v1/guard/service/mapping [POST]
func (s *guardService) AddServiceMapping(r *ghttp.Request) {
	var mapping model.GuardServiceMappingReq
	if err := r.ParseForm(&mapping); err != nil {
		s.FailJsonExit(r, err.Error())
		return
	}

	if _, err := service.AddServiceMapping(&mapping); err != nil {
		s.FailJsonExit(r, err.Error())
		return
	}

	s.SusJsonExit(r, "添加成功")
}

// UpdateServiceMapping
// @Summary 更新服务映射
// @Description 更新服务映射
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Produce json
// @Param id path int true "映射ID"
// @Param mapping body model.GuardServiceMappingReq true "映射信息"
// @Success 200 {object} response.Response{} "成功返回"
// @Router /api/v1/guard/service/mapping [PUT]
func (s *guardService) UpdateServiceMapping(r *ghttp.Request) {
	id := r.GetInt("id")
	if id <= 0 {
		s.FailJsonExit(r, "映射ID不能为空")
		return
	}

	var mapping model.GuardServiceMappingReq
	if err := r.ParseForm(&mapping); err != nil {
		s.FailJsonExit(r, err.Error())
		return
	}

	if _, err := service.UpdateServiceMapping(id, &mapping); err != nil {
		s.FailJsonExit(r, err.Error())
		return
	}

	s.SusJsonExit(r, "更新成功")
}

// DeleteServiceMapping
// @Summary 删除服务映射
// @Description 删除服务映射
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Produce json
// @Param id path int true "映射ID"
// @Success 200 {object} response.Response{} "成功返回"
// @Router /api/v1/guard/service/mapping [DELETE]
func (s *guardService) DeleteServiceMapping(r *ghttp.Request) {
	id := r.GetInt("id")
	if id <= 0 {
		s.FailJsonExit(r, "映射ID不能为空")
		return
	}

	if _, err := service.DeleteServiceMapping(id); err != nil {
		s.FailJsonExit(r, err.Error())
		return
	}

	s.SusJsonExit(r, "删除成功")
}

// GetModbusRegisterData
// @Summary 获取Modbus寄存器数据
// @Description 获取Modbus寄存器数据
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Produce json
// @Param serviceId path int true "服务ID"
// @Success 200 {object} response.Response{data=[]map[string]interface{}} "成功返回"
// @Router /api/v1/guard/service/register-data [GET]
func (s *guardService) GetModbusRegisterData(r *ghttp.Request) {
	serviceId := r.GetInt("serviceId")
	if serviceId <= 0 {
		s.FailJsonExit(r, "服务ID不能为空")
		return
	}

	data, err := service.GetModbusRegisterData(serviceId)
	if err != nil {
		s.FailJsonExit(r, err.Error())
		return
	}

	s.SusJsonExit(r, data)
}

// SetModbusRegisterByMapping
// @Summary 通过映射设置Modbus寄存器值
// @Description 通过映射设置Modbus寄存器值
// @X-module  {"name":"guard"}
// @Tags service,20241101NEW
// @Accept json
// @Produce json
// @Param service_id path int true "服务ID"
// @Param address query int true "寄存器地址"
// @Param value query string true "寄存器值"
// @Success 200 {object} response.Response{} "成功返回"
// @Router /api/v1/guard/service/register [PUT]
func (s *guardService) SetModbusRegisterByMapping(r *ghttp.Request) {
	serviceId := r.GetInt("service_id")
	if serviceId <= 0 {
		s.FailJsonExit(r, "服务ID不能为空")
		return
	}

	address := r.GetInt("address")
	if address <= 0 {
		s.FailJsonExit(r, "寄存器地址不能为空")
		return
	}

	value := r.GetString("value")
	if value == "" {
		s.FailJsonExit(r, "寄存器值不能为空")
		return
	}

	err := service.SetModbusRegister(serviceId, uint16(address), value)
	if err != nil {
		s.FailJsonExit(r, err.Error())
		return
	}

	s.SusJsonExit(r, "设置寄存器值成功")
}
