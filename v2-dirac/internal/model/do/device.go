// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Device is the golang structure of table dirac_device for DAO operations like Where/Data.
type Device struct {
	g.Meta    `orm:"table:dirac_device, do:true"`
	Id        interface{} // id
	Gateway   interface{} // 网关标识
	Param     interface{} // 设备信息
	Channel   interface{} // 通道ID
	PrjId     interface{} // 项目ID
	Remark    interface{} // 备注
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 删除时间
}
