// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BrokerSubscriptionDao is the data access object for table dirac_broker_subscription.
type BrokerSubscriptionDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns BrokerSubscriptionColumns // columns contains all the column names of Table for convenient usage.
}

// BrokerSubscriptionColumns defines and stores column names for table dirac_broker_subscription.
type BrokerSubscriptionColumns struct {
	Subscription string // 订阅的主题
}

// brokerSubscriptionColumns holds the columns for table dirac_broker_subscription.
var brokerSubscriptionColumns = BrokerSubscriptionColumns{
	Subscription: "subscription",
}

// NewBrokerSubscriptionDao creates and returns a new DAO object for table data access.
func NewBrokerSubscriptionDao() *BrokerSubscriptionDao {
	return &BrokerSubscriptionDao{
		group:   "default",
		table:   "dirac_broker_subscription",
		columns: brokerSubscriptionColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BrokerSubscriptionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BrokerSubscriptionDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BrokerSubscriptionDao) Columns() BrokerSubscriptionColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BrokerSubscriptionDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BrokerSubscriptionDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BrokerSubscriptionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
