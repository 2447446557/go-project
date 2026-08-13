// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ControlStrategyTimeDao is the data access object for table dirac_control_strategy_time.
type ControlStrategyTimeDao struct {
	table   string                     // table is the underlying table name of the DAO.
	group   string                     // group is the database configuration group name of current DAO.
	columns ControlStrategyTimeColumns // columns contains all the column names of Table for convenient usage.
}

// ControlStrategyTimeColumns defines and stores column names for table dirac_control_strategy_time.
type ControlStrategyTimeColumns struct {
	Id           string //
	StrategyId   string //
	DayStartTime string // 开启时间
	DayEndTime   string // 关闭时间
	StartType    string // 开启类型(beforeSunrise:日出前，afterSunrise:日出后，beforeSundown:日落前，afterSundown:日落后)
	EndType      string // 关闭类型(beforeSunrise:日出前，afterSunrise:日出后，beforeSundown:日落前，afterSundown:日落后)
	CreatedAt    string //
	UpdatedAt    string //
	DeletedAt    string //
}

// controlStrategyTimeColumns holds the columns for table dirac_control_strategy_time.
var controlStrategyTimeColumns = ControlStrategyTimeColumns{
	Id:           "id",
	StrategyId:   "strategy_id",
	DayStartTime: "day_start_time",
	DayEndTime:   "day_end_time",
	StartType:    "start_type",
	EndType:      "end_type",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	DeletedAt:    "deleted_at",
}

// NewControlStrategyTimeDao creates and returns a new DAO object for table data access.
func NewControlStrategyTimeDao() *ControlStrategyTimeDao {
	return &ControlStrategyTimeDao{
		group:   "default",
		table:   "dirac_control_strategy_time",
		columns: controlStrategyTimeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ControlStrategyTimeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *ControlStrategyTimeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ControlStrategyTimeDao) Columns() ControlStrategyTimeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ControlStrategyTimeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ControlStrategyTimeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ControlStrategyTimeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
