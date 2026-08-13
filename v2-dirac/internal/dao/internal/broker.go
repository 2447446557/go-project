// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BrokerDao is the data access object for table dirac_broker.
type BrokerDao struct {
	table   string        // table is the underlying table name of the DAO.
	group   string        // group is the database configuration group name of current DAO.
	columns BrokerColumns // columns contains all the column names of Table for convenient usage.
}

// BrokerColumns defines and stores column names for table dirac_broker.
type BrokerColumns struct {
	Id       string // ID
	Name     string // Broker名称
	ClientID string // mqttClientID
	Ip       string // broker请求地址
	Port     string // 端口号
	Location string // 安装位置
}

// brokerColumns holds the columns for table dirac_broker.
var brokerColumns = BrokerColumns{
	Id:       "id",
	Name:     "name",
	ClientID: "clientID",
	Ip:       "ip",
	Port:     "port",
	Location: "location",
}

// NewBrokerDao creates and returns a new DAO object for table data access.
func NewBrokerDao() *BrokerDao {
	return &BrokerDao{
		group:   "default",
		table:   "dirac_broker",
		columns: brokerColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BrokerDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BrokerDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BrokerDao) Columns() BrokerColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BrokerDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BrokerDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BrokerDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
