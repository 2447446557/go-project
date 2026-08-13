// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DeviceRegisterDao is the data access object for table dirac_device_register.
type DeviceRegisterDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns DeviceRegisterColumns // columns contains all the column names of Table for convenient usage.
}

// DeviceRegisterColumns defines and stores column names for table dirac_device_register.
type DeviceRegisterColumns struct {
	DeviceId   string // 设备ID
	RegisterId string // 注册ID
	Status     string // 注册的结果 0 未响应 1 已注册 2 已安装 3 注册失败 4 安装失败 5 已删除
	Remark     string // 备注
}

// deviceRegisterColumns holds the columns for table dirac_device_register.
var deviceRegisterColumns = DeviceRegisterColumns{
	DeviceId:   "device_id",
	RegisterId: "register_id",
	Status:     "status",
	Remark:     "remark",
}

// NewDeviceRegisterDao creates and returns a new DAO object for table data access.
func NewDeviceRegisterDao() *DeviceRegisterDao {
	return &DeviceRegisterDao{
		group:   "default",
		table:   "dirac_device_register",
		columns: deviceRegisterColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *DeviceRegisterDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *DeviceRegisterDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *DeviceRegisterDao) Columns() DeviceRegisterColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *DeviceRegisterDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *DeviceRegisterDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *DeviceRegisterDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
