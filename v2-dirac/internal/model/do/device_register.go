// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// DeviceRegister is the golang structure of table dirac_device_register for DAO operations like Where/Data.
type DeviceRegister struct {
	g.Meta     `orm:"table:dirac_device_register, do:true"`
	DeviceId   interface{} // 设备ID
	RegisterId interface{} // 注册ID
	Status     interface{} // 注册的结果 0 未响应 1 已注册 2 已安装 3 注册失败 4 安装失败 5 已删除
	Remark     interface{} // 备注
}
