package dao

import (
	"database/sql"
	"messier/app/dao/internal"
	"messier/app/model"

	"github.com/gogf/gf/frame/g"
)

// GuardServiceMappingDao is the manager for logic model data accessing and custom defined data operations functions management.
type GuardServiceMappingDao struct {
	*internal.GuardServiceMappingDao
}

var (
	// GuardServiceMapping is the instance of GuardServiceMappingDao
	GuardServiceMapping = newGuardServiceMappingDao()
)

// newGuardServiceMappingDao creates and returns a new DAO object for table data access.
func newGuardServiceMappingDao() *GuardServiceMappingDao {
	return &GuardServiceMappingDao{
		internal.NewGuardServiceMappingDao(),
	}
}

// GetListByServiceId 根据服务ID获取映射列表
func (d *GuardServiceMappingDao) GetListByServiceId(serviceId int) ([]*model.GuardServiceMapping, error) {
	var mappings []*model.GuardServiceMapping
	err := d.Where("service_id", serviceId).Order("address asc").Scan(&mappings)
	return mappings, err
}

// GetListByServiceIdWithInfo 根据服务ID获取映射列表（包含节点名称、字段名称和当前值）
func (d *GuardServiceMappingDao) GetListByServiceIdWithInfo(serviceId int) ([]*model.GuardServiceMappingResp, error) {
	var mappings []*model.GuardServiceMapping
	err := d.Where("service_id", serviceId).Order("address asc").Scan(&mappings)
	if err != nil {
		return nil, err
	}

	// 转换为响应格式并填充额外信息
	var respList []*model.GuardServiceMappingResp
	for _, mapping := range mappings {
		resp := &model.GuardServiceMappingResp{
			Id:         mapping.Id,
			ServiceId:  mapping.ServiceId,
			Address:    mapping.Address,
			NodeId:     mapping.NodeId,
			Field:      mapping.Field,
			NodeName:   "",  // 将在service层填充
			FieldName:  "",  // 将在service层填充
			Value:      nil, // 将在service层填充
			CreateTime: mapping.CreateTime,
			UpdateTime: mapping.UpdateTime,
		}
		respList = append(respList, resp)
	}

	return respList, nil
}

// GetByAddress 根据服务ID和地址获取映射
func (d *GuardServiceMappingDao) GetByAddress(serviceId, address int) (*model.GuardServiceMapping, error) {
	var mapping *model.GuardServiceMapping
	err := d.Where(g.Map{
		"service_id": serviceId,
		"address":    address,
	}).Scan(&mapping)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	return mapping, nil
}

// Add 添加映射
func (d *GuardServiceMappingDao) Add(mapping *model.GuardServiceMappingReq) (int64, error) {
	res, err := d.Data(mapping).FieldsEx(d.C.Id).Insert()
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	return res.RowsAffected()
}

// Update 更新映射
func (d *GuardServiceMappingDao) Update(mapping *model.GuardServiceMappingReq) (int64, error) {
	res, err := d.Data(mapping).Where("id", mapping.Id).Update()
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Delete 删除映射
func (d *GuardServiceMappingDao) Delete(id int) (int64, error) {
	res, err := d.Where("id", id).Delete()
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteByServiceId 根据服务ID删除映射
func (d *GuardServiceMappingDao) DeleteByServiceId(serviceId int) (int64, error) {
	res, err := d.Where("service_id", serviceId).Delete()
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
