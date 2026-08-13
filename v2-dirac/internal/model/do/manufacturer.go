// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Manufacturer is the golang structure of table dirac_manufacturer for DAO operations like Where/Data.
type Manufacturer struct {
	g.Meta    `orm:"table:dirac_manufacturer, do:true"`
	Id        interface{} // 生产厂家ID
	Name      interface{} // 厂家名称
	Flag      interface{} // 厂家标识
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 删除时间
}
