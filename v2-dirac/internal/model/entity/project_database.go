// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProjectDatabase is the golang structure for table project_database.
type ProjectDatabase struct {
	ProjectId string `json:"projectId" orm:"project_id" ` // 项目id
	DbName    string `json:"dbName"    orm:"db_name"    ` // 对应influx数据库名
}
