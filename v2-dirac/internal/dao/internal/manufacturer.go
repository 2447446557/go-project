// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ManufacturerDao is the data access object for table dirac_manufacturer.
type ManufacturerDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ManufacturerColumns // columns contains all the column names of Table for convenient usage.
}

// ManufacturerColumns defines and stores column names for table dirac_manufacturer.
type ManufacturerColumns struct {
	Id        string // 生产厂家ID
	Name      string // 厂家名称
	Flag      string // 厂家标识
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	DeletedAt string // 删除时间
}

// manufacturerColumns holds the columns for table dirac_manufacturer.
var manufacturerColumns = ManufacturerColumns{
	Id:        "id",
	Name:      "name",
	Flag:      "flag",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewManufacturerDao creates and returns a new DAO object for table data access.
func NewManufacturerDao() *ManufacturerDao {
	return &ManufacturerDao{
		group:   "default",
		table:   "dirac_manufacturer",
		columns: manufacturerColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ManufacturerDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *ManufacturerDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ManufacturerDao) Columns() ManufacturerColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ManufacturerDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ManufacturerDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ManufacturerDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
