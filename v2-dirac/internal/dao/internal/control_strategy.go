// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ControlStrategyDao is the data access object for table dirac_control_strategy.
type ControlStrategyDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns ControlStrategyColumns // columns contains all the column names of Table for convenient usage.
}

// ControlStrategyColumns defines and stores column names for table dirac_control_strategy.
type ControlStrategyColumns struct {
	Id            string //
	StrategyId    string // 策略id
	Name          string // 策略名称
	ExecutionTime string // 启用日期
	PlanStart     string // 开始时间
	PlanEnd       string // 结束时间
	Param         string // 参数
	Status        string // 状态
	RepeatMode    string // 重复模式(1:不重复，2:按年，3:按日，4:日出日落，5:按周)
	PlanFrequency string // 计划频次（周）
	Device        string // 关联设备
	CreatedAt     string //
	UpdatedAt     string //
	DeletedAt     string //
}

// controlStrategyColumns holds the columns for table dirac_control_strategy.
var controlStrategyColumns = ControlStrategyColumns{
	Id:            "id",
	StrategyId:    "strategy_id",
	Name:          "name",
	ExecutionTime: "execution_time",
	PlanStart:     "plan_start",
	PlanEnd:       "plan_end",
	Param:         "param",
	Status:        "status",
	RepeatMode:    "repeat_mode",
	PlanFrequency: "plan_frequency",
	Device:        "device",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
}

// NewControlStrategyDao creates and returns a new DAO object for table data access.
func NewControlStrategyDao() *ControlStrategyDao {
	return &ControlStrategyDao{
		group:   "default",
		table:   "dirac_control_strategy",
		columns: controlStrategyColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ControlStrategyDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *ControlStrategyDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ControlStrategyDao) Columns() ControlStrategyColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ControlStrategyDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ControlStrategyDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ControlStrategyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
