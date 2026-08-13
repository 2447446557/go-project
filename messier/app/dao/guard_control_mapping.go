package dao

import (
	"database/sql"
	"messier/app/model"

	"github.com/gogf/gf/frame/g"
)

var GuardControlMapping = new(guardControlMappingDao)

type guardControlMappingDao struct{}

// GetById 根据ID获取控制映射
func (d *guardControlMappingDao) GetById(id int) (*model.GuardControlMapping, error) {
	var mapping model.GuardControlMapping
	err := g.DB().Model("guard_control_mapping").Where("id", id).Scan(&mapping)
	if err != nil {
		return nil, err
	}
	if mapping.Id == 0 {
		return nil, nil
	}
	return &mapping, nil
}

// GetByAddress 根据服务ID和地址获取控制映射
func (d *guardControlMappingDao) GetByAddress(serviceId, address int) ([]*model.GuardControlMapping, error) {
	var mapping []*model.GuardControlMapping
	err := g.DB().Model("guard_control_mapping").Where("service_id", serviceId).Where("address", address).Scan(&mapping)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	return mapping, nil
}

// GetByAddressAndType 根据服务ID和地址获取控制映射
func (d *guardControlMappingDao) GetByAddressAndType(serviceId, address int, t string) ([]*model.GuardControlMapping, error) {
	var mapping []*model.GuardControlMapping
	err := g.DB().Model("guard_control_mapping").Where("service_id", serviceId).Where("address", address).Where("type", t).Scan(&mapping)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	return mapping, nil
}

// GetByAddress 根据服务ID和地址获取控制映射
func (d *guardControlMappingDao) GetByAddressAndValue(serviceId, address, value int) (*model.GuardControlMapping, error) {
	var mapping model.GuardControlMapping
	err := g.DB().Model("guard_control_mapping").Where("service_id", serviceId).Where("address", address).Where("want", value).Scan(&mapping)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if mapping.Id == 0 {
		return nil, nil
	}
	return &mapping, nil
}

// GetListByServiceId 根据服务ID获取控制映射列表
func (d *guardControlMappingDao) GetListByServiceId(serviceId int) ([]*model.GuardControlMapping, error) {
	var mappings []*model.GuardControlMapping
	err := g.DB().Model("guard_control_mapping").Where("service_id", serviceId).Order("address asc").Scan(&mappings)
	return mappings, err
}

// GetListByNodeId 根据节点ID获取控制映射列表
func (d *guardControlMappingDao) GetListByNodeId(nodeId int) ([]*model.GuardControlMapping, error) {
	var mappings []*model.GuardControlMapping
	err := g.DB().Model("guard_control_mapping").Where("node_id", nodeId).Order("address asc").Scan(&mappings)
	return mappings, err
}

// GetAll 获取所有控制映射
func (d *guardControlMappingDao) GetAll() ([]*model.GuardControlMapping, error) {
	var mappings []*model.GuardControlMapping
	err := g.DB().Model("guard_control_mapping").Order("id desc").Scan(&mappings)
	return mappings, err
}

// GetByStatus 根据状态获取控制映射列表
func (d *guardControlMappingDao) GetByStatus(status int) ([]*model.GuardControlMapping, error) {
	var mappings []*model.GuardControlMapping
	err := g.DB().Model("guard_control_mapping").Where("status", status).Order("id desc").Scan(&mappings)
	return mappings, err
}

// Add 添加控制映射
func (d *guardControlMappingDao) Add(mapping *model.GuardControlMappingAddReq) (int64, error) {
	result, err := g.DB().Model("guard_control_mapping").Data(g.Map{
		"service_id":  mapping.ServiceId,
		"address":     mapping.Address,
		"node_id":     mapping.NodeId,
		"field":       mapping.Field,
		"want":        mapping.Want,
		"type":        mapping.Type,
		"cmd":         mapping.Cmd,
		"description": mapping.Description,
		"status":      mapping.Status,
	}).Insert()
	if err != nil {
		return 0, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected, nil
}

// Update 更新控制映射
func (d *guardControlMappingDao) Update(mapping *model.GuardControlMappingModifyReq) (int64, error) {
	result, err := g.DB().Model("guard_control_mapping").Data(g.Map{
		"service_id":  mapping.ServiceId,
		"address":     mapping.Address,
		"node_id":     mapping.NodeId,
		"field":       mapping.Field,
		"want":        mapping.Want,
		"type":        mapping.Type,
		"cmd":         mapping.Cmd,
		"description": mapping.Description,
		"status":      mapping.Status,
	}).Where("id", mapping.Id).Update()
	if err != nil {
		return 0, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected, nil
}

// Delete 删除控制映射
func (d *guardControlMappingDao) Delete(id int) (int64, error) {
	result, err := g.DB().Model("guard_control_mapping").Where("id", id).Delete()
	if err != nil {
		return 0, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected, nil
}

// DeleteByServiceId 根据服务ID删除控制映射
func (d *guardControlMappingDao) DeleteByServiceId(serviceId int) (int64, error) {
	result, err := g.DB().Model("guard_control_mapping").Where("service_id", serviceId).Delete()
	if err != nil {
		return 0, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected, nil
}

// UpdateStatus 更新控制映射状态
func (d *guardControlMappingDao) UpdateStatus(id, status int) (int64, error) {
	result, err := g.DB().Model("guard_control_mapping").Data(g.Map{
		"status": status,
	}).Where("id", id).Update()
	if err != nil {
		return 0, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected, nil
}

// CheckAddressExist 检查地址是否已存在
func (d *guardControlMappingDao) CheckAddressExist(serviceId, address int) (bool, error) {
	count, err := g.DB().Model("guard_control_mapping").Where("service_id", serviceId).Where("address", address).Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CheckAddressExistExcludeId 检查地址是否已存在（排除指定ID）
func (d *guardControlMappingDao) CheckAddressExistExcludeId(serviceId, address, excludeId int) (bool, error) {
	count, err := g.DB().Model("guard_control_mapping").Where("service_id", serviceId).Where("address", address).Where("id != ?", excludeId).Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// SelectListByPage 分页查询控制映射列表
func (d *guardControlMappingDao) SelectListByPage(req *model.GuardControlMappingSearchReq) (total, page int, list []*model.GuardControlMapping, err error) {
	m := g.DB().Model("guard_control_mapping")

	if req.ServiceId > 0 {
		m = m.Where("service_id", req.ServiceId)
	}
	if req.NodeId > 0 {
		m = m.Where("node_id", req.NodeId)
	}
	if req.Field != "" {
		m = m.Where("field like ?", "%"+req.Field+"%")
	}
	if req.Type != "" {
		m = m.Where("type", req.Type)
	}
	if req.Status > 0 {
		m = m.Where("status", req.Status)
	}

	total, err = m.Count()
	if err != nil {
		return 0, 0, nil, err
	}

	if req.PageNum == 0 {
		req.PageNum = 1
	}
	page = req.PageNum

	if req.PageSize == 0 {
		req.PageSize = 10
	}

	err = m.Page(page, req.PageSize).Order("id desc").Scan(&list)
	if err != nil {
		return 0, 0, nil, err
	}

	return total, page, list, nil
}
