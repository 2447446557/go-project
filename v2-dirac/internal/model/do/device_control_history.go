// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DeviceControlHistory is the golang structure of table dirac_device_control_history for DAO operations like Where/Data.
type DeviceControlHistory struct {
	g.Meta    `orm:"table:dirac_device_control_history, do:true"`
	MessageId interface{} // 消息ID
	ChannelId interface{} // 通道ID
	RecordId  interface{} //
	Command   interface{} // 参数命令
	Value     interface{} // 参数值
	Status    interface{} // 0 未响应 1 成功 2 失败
	Result    interface{} // 返回结果
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
}
