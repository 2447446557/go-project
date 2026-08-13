// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Role is the golang structure for table role.
type Role struct {
	Id             uint        `json:"id"             orm:"id"             ` //
	PrjId          uint        `json:"prjId"          orm:"prj_id"         ` // 项目Id
	Type           uint        `json:"type"           orm:"type"           ` // 角色类型 1 政府用户 2 机构用户
	Sort           uint        `json:"sort"           orm:"sort"           ` // 排序
	Name           string      `json:"name"           orm:"name"           ` // 角色名称
	Remark         string      `json:"remark"         orm:"remark"         ` // 备注
	AllowNextLevel uint        `json:"allowNextLevel" orm:"allowNextLevel" ` // 是否允许进入下一层 1 允许 2 不允许
	Status         uint        `json:"status"         orm:"status"         ` // 状态;0:禁用;1:正常
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"     ` // 创建时间
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"     ` // 更新时间
}
