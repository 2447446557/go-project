// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DeviceControlHistoryDao is the data access object for table dirac_device_control_history.
type DeviceControlHistoryDao struct {
	table   string                      // table is the underlying table name of the DAO.
	group   string                      // group is the database configuration group name of current DAO.
	columns DeviceControlHistoryColumns // columns contains all the column names of Table for convenient usage.
}

// DeviceControlHistoryColumns defines and stores column names for table dirac_device_control_history.
type DeviceControlHistoryColumns struct {
	MessageId string // 消息ID
	ChannelId string // 通道ID
	RecordId  string //
	Command   string // 参数命令
	Value     string // 参数值
	Status    string // 0 未响应 1 成功 2 失败
	Result    string // 返回结果
	CreatedAt string //
	UpdatedAt string //
	DeletedAt string //
}

// deviceControlHistoryColumns holds the columns for table dirac_device_control_history.
var deviceControlHistoryColumns = DeviceControlHistoryColumns{
	MessageId: "message_id",
	ChannelId: "channel_id",
	RecordId:  "record_id",
	Command:   "command",
	Value:     "value",
	Status:    "status",
	Result:    "result",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewDeviceControlHistoryDao creates and returns a new DAO object for table data access.
func NewDeviceControlHistoryDao() *DeviceControlHistoryDao {
	return &DeviceControlHistoryDao{
		group:   "default",
		table:   "dirac_device_control_history",
		columns: deviceControlHistoryColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *DeviceControlHistoryDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *DeviceControlHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *DeviceControlHistoryDao) Columns() DeviceControlHistoryColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *DeviceControlHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *DeviceControlHistoryDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *DeviceControlHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
