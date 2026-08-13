// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Gateway is the golang structure of table dirac_gateway for DAO operations like Where/Data.
type Gateway struct {
	g.Meta    `orm:"table:dirac_gateway, do:true"`
	Id        interface{} // 网关ID
	Name      interface{} // 网关名称
	Flag      interface{} // 网关标识
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 删除时间
}
