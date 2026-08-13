// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProjectDatabaseDao is the data access object for table project_database.
type ProjectDatabaseDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns ProjectDatabaseColumns // columns contains all the column names of Table for convenient usage.
}

// ProjectDatabaseColumns defines and stores column names for table project_database.
type ProjectDatabaseColumns struct {
	ProjectId string // 项目id
	DbName    string // 对应influx数据库名
}

// projectDatabaseColumns holds the columns for table project_database.
var projectDatabaseColumns = ProjectDatabaseColumns{
	ProjectId: "project_id",
	DbName:    "db_name",
}

// NewProjectDatabaseDao creates and returns a new DAO object for table data access.
func NewProjectDatabaseDao() *ProjectDatabaseDao {
	return &ProjectDatabaseDao{
		group:   "default",
		table:   "project_database",
		columns: projectDatabaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProjectDatabaseDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *ProjectDatabaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProjectDatabaseDao) Columns() ProjectDatabaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProjectDatabaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProjectDatabaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProjectDatabaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
