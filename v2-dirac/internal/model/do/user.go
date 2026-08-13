// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// User is the golang structure of table user for DAO operations like Where/Data.
type User struct {
	g.Meta     `orm:"table:user, do:true"`
	Id         interface{} //
	Name       interface{} // 用户名
	Nickname   interface{} // 用户昵称
	PrjId      interface{} // 项目ID
	Email      interface{} //
	Phone      interface{} //
	Password   interface{} // 登录密码;cmf_password加密
	Salt       interface{} // 加密盐
	Status     interface{} // 用户状态;1:正常 2:禁用,
	Remark     interface{} // 备注
	Avatar     interface{} // 头像
	RoleId     interface{} //
	LandingUrl interface{} //
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 更新时间
	DeletedAt  *gtime.Time // 删除时间
}
