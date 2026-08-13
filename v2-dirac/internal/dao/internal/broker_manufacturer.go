// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BrokerManufacturerDao is the data access object for table dirac_broker_manufacturer.
type BrokerManufacturerDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns BrokerManufacturerColumns // columns contains all the column names of Table for convenient usage.
}

// BrokerManufacturerColumns defines and stores column names for table dirac_broker_manufacturer.
type BrokerManufacturerColumns struct {
	BrokerId     string // brokerID
	Manufacturer string // 生产厂家标识
}

// brokerManufacturerColumns holds the columns for table dirac_broker_manufacturer.
var brokerManufacturerColumns = BrokerManufacturerColumns{
	BrokerId:     "broker_id",
	Manufacturer: "manufacturer",
}

// NewBrokerManufacturerDao creates and returns a new DAO object for table data access.
func NewBrokerManufacturerDao() *BrokerManufacturerDao {
	return &BrokerManufacturerDao{
		group:   "default",
		table:   "dirac_broker_manufacturer",
		columns: brokerManufacturerColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BrokerManufacturerDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BrokerManufacturerDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BrokerManufacturerDao) Columns() BrokerManufacturerColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BrokerManufacturerDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BrokerManufacturerDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BrokerManufacturerDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
