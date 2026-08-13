// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ControlStrategyConditionDao is the data access object for table dirac_control_strategy_condition.
type ControlStrategyConditionDao struct {
	table   string                          // table is the underlying table name of the DAO.
	group   string                          // group is the database configuration group name of current DAO.
	columns ControlStrategyConditionColumns // columns contains all the column names of Table for convenient usage.
}

// ControlStrategyConditionColumns defines and stores column names for table dirac_control_strategy_condition.
type ControlStrategyConditionColumns struct {
	Id               string // ID
	StrategyId       string // 策略ID
	Preconditions    string // 前置条件
	ExecuteFrequency string // 执行频次（时间 单位为s）
	JudgingCondition string // 判断条件
	CreateBy         string // 创建人
	UpdateBy         string // 更新人
	CreateTime       string // 创建时间
	UpdateTime       string // 更新时间
	DelFlag          string // 是否删除
}

// controlStrategyConditionColumns holds the columns for table dirac_control_strategy_condition.
var controlStrategyConditionColumns = ControlStrategyConditionColumns{
	Id:               "id",
	StrategyId:       "strategy_id",
	Preconditions:    "preconditions",
	ExecuteFrequency: "execute_frequency",
	JudgingCondition: "judging_condition",
	CreateBy:         "create_by",
	UpdateBy:         "update_by",
	CreateTime:       "create_time",
	UpdateTime:       "update_time",
	DelFlag:          "del_flag",
}

// NewControlStrategyConditionDao creates and returns a new DAO object for table data access.
func NewControlStrategyConditionDao() *ControlStrategyConditionDao {
	return &ControlStrategyConditionDao{
		group:   "default",
		table:   "dirac_control_strategy_condition",
		columns: controlStrategyConditionColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ControlStrategyConditionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *ControlStrategyConditionDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ControlStrategyConditionDao) Columns() ControlStrategyConditionColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ControlStrategyConditionDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ControlStrategyConditionDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ControlStrategyConditionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
