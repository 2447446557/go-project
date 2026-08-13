// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataLostDao is the data access object for table data_lost.
type DataLostDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns DataLostColumns // columns contains all the column names of Table for convenient usage.
}

// DataLostColumns defines and stores column names for table data_lost.
type DataLostColumns struct {
	Id      string //
	Topic   string //
	Message string //
	Status  string // 0未操作，1已操作
}

// dataLostColumns holds the columns for table data_lost.
var dataLostColumns = DataLostColumns{
	Id:      "id",
	Topic:   "topic",
	Message: "message",
	Status:  "status",
}

// NewDataLostDao creates and returns a new DAO object for table data access.
func NewDataLostDao() *DataLostDao {
	return &DataLostDao{
		group:   "default",
		table:   "data_lost",
		columns: dataLostColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *DataLostDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *DataLostDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *DataLostDao) Columns() DataLostColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *DataLostDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *DataLostDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *DataLostDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
