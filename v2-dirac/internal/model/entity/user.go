// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// User is the golang structure for table user.
type User struct {
	Id         uint        `json:"id"         orm:"id"          ` //
	Name       string      `json:"name"       orm:"name"        ` // 用户名
	Nickname   string      `json:"nickname"   orm:"nickname"    ` // 用户昵称
	PrjId      uint        `json:"prjId"      orm:"prj_id"      ` // 项目ID
	Email      string      `json:"email"      orm:"email"       ` //
	Phone      string      `json:"phone"      orm:"phone"       ` //
	Password   string      `json:"password"   orm:"password"    ` // 登录密码;cmf_password加密
	Salt       string      `json:"salt"       orm:"salt"        ` // 加密盐
	Status     uint        `json:"status"     orm:"status"      ` // 用户状态;1:正常 2:禁用,
	Remark     string      `json:"remark"     orm:"remark"      ` // 备注
	Avatar     string      `json:"avatar"     orm:"avatar"      ` // 头像
	RoleId     string      `json:"roleId"     orm:"role_id"     ` //
	LandingUrl string      `json:"landingUrl" orm:"landing_url" ` //
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  ` // 创建时间
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  ` // 更新时间
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  ` // 删除时间
}
