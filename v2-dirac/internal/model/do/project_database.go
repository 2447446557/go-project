// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProjectDatabase is the golang structure of table project_database for DAO operations like Where/Data.
type ProjectDatabase struct {
	g.Meta    `orm:"table:project_database, do:true"`
	ProjectId interface{} // 项目id
	DbName    interface{} // 对应influx数据库名
}
