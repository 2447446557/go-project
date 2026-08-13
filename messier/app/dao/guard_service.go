package dao

import (
	"database/sql"
	"messier/app/model"

	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/frame/g"
)

var GuardService = new(guardService)

type guardService struct{}

// C 返回数据库表字段
func (d *guardService) C() *gdb.Model {
	return g.DB().Model("guard_service")
}

// CreateAndGetId 创建服务并返回ID
func (d *guardService) CreateAndGetId(data *model.GuardService, tx ...*gdb.TX) (int64, error) {
	if len(tx) > 0 {
		return d.C().TX(tx[0]).InsertAndGetId(data)
	}
	return d.C().InsertAndGetId(data)
}

// Update 更新服务
func (d *guardService) Update(data *model.GuardService, tx ...*gdb.TX) error {
	if len(tx) > 0 {
		_, err := d.C().TX(tx[0]).Where("id", data.Id).Update(data)
		return err
	}
	_, err := d.C().Where("id", data.Id).FieldsEx("id", "create_time").Update(data)
	return err
}

// Delete 删除服务
func (d *guardService) Delete(id int, tx ...*gdb.TX) error {
	if len(tx) > 0 {
		_, err := d.C().TX(tx[0]).Where("id", id).Delete()
		return err
	}
	_, err := d.C().Where("id", id).Delete()
	return err
}

// GetById 根据ID获取服务
func (d *guardService) GetById(id int) (*model.GuardService, error) {
	var service *model.GuardService
	err := d.C().Where("id", id).Scan(&service)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	return service, nil
}

// CheckNameExist 检查服务名称是否存在
func (d *guardService) CheckNameExist(name string, excludeId ...int) (bool, error) {
	query := d.C().Where("name", name)
	if len(excludeId) > 0 {
		query = query.Where("id != ?", excludeId[0])
	}
	count, err := query.Count()
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	return count > 0, nil
}

// CheckPortExist 检查端口是否被占用
func (d *guardService) CheckPortExist(port int, excludeId ...int) (bool, error) {
	query := d.C().Where("port", port)
	if len(excludeId) > 0 {
		query = query.Where("id != ?", excludeId[0])
	}
	count, err := query.Count()
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	return count > 0, nil
}

// GetByStatus 根据状态获取服务列表
func (d *guardService) GetByStatus(status int) ([]*model.GuardService, error) {
	var services []*model.GuardService
	err := d.C().Where("status", status).Scan(&services)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	return services, nil
}

// GetAll 获取所有服务
func (d *guardService) GetAll() ([]*model.GuardService, error) {
	var services []*model.GuardService
	err := d.C().Order("create_time desc").Scan(&services)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	return services, nil
}

// UpdateStatus 更新服务状态
func (d *guardService) UpdateStatus(id int, status int, tx ...*gdb.TX) error {
	if len(tx) > 0 {
		_, err := d.C().TX(tx[0]).Where("id", id).Update(g.Map{"status": status})
		return err
	}
	_, err := d.C().Where("id", id).Update(g.Map{"status": status})
	return err
}
