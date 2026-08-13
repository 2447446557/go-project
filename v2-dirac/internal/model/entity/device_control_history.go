// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DeviceControlHistory is the golang structure for table device_control_history.
type DeviceControlHistory struct {
	MessageId string      `json:"messageId" orm:"message_id" ` // 消息ID
	ChannelId string      `json:"channelId" orm:"channel_id" ` // 通道ID
	RecordId  string      `json:"recordId"  orm:"record_id"  ` //
	Command   string      `json:"command"   orm:"command"    ` // 参数命令
	Value     string      `json:"value"     orm:"value"      ` // 参数值
	Status    int         `json:"status"    orm:"status"     ` // 0 未响应 1 成功 2 失败
	Result    string      `json:"result"    orm:"result"     ` // 返回结果
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` //
}
