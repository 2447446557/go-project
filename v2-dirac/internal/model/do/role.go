// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Role is the golang structure of table role for DAO operations like Where/Data.
type Role struct {
	g.Meta         `orm:"table:role, do:true"`
	Id             interface{} //
	PrjId          interface{} // 项目Id
	Type           interface{} // 角色类型 1 政府用户 2 机构用户
	Sort           interface{} // 排序
	Name           interface{} // 角色名称
	Remark         interface{} // 备注
	AllowNextLevel interface{} // 是否允许进入下一层 1 允许 2 不允许
	Status         interface{} // 状态;0:禁用;1:正常
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
}
