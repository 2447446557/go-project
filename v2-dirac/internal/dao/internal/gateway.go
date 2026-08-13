// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// GatewayDao is the data access object for table dirac_gateway.
type GatewayDao struct {
	table   string         // table is the underlying table name of the DAO.
	group   string         // group is the database configuration group name of current DAO.
	columns GatewayColumns // columns contains all the column names of Table for convenient usage.
}

// GatewayColumns defines and stores column names for table dirac_gateway.
type GatewayColumns struct {
	Id        string // 网关ID
	Name      string // 网关名称
	Flag      string // 网关标识
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	DeletedAt string // 删除时间
}

// gatewayColumns holds the columns for table dirac_gateway.
var gatewayColumns = GatewayColumns{
	Id:        "id",
	Name:      "name",
	Flag:      "flag",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewGatewayDao creates and returns a new DAO object for table data access.
func NewGatewayDao() *GatewayDao {
	return &GatewayDao{
		group:   "default",
		table:   "dirac_gateway",
		columns: gatewayColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *GatewayDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *GatewayDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *GatewayDao) Columns() GatewayColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *GatewayDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *GatewayDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *GatewayDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
