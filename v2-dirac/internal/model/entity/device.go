// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Device is the golang structure for table device.
type Device struct {
	Id        uint        `json:"id"        orm:"id"         ` // id
	Gateway   string      `json:"gateway"   orm:"gateway"    ` // 网关标识
	Param     string      `json:"param"     orm:"param"      ` // 设备信息
	Channel   string      `json:"channel"   orm:"channel"    ` // 通道ID
	PrjId     string      `json:"prjId"     orm:"prjId"      ` // 项目ID
	Remark    string      `json:"remark"    orm:"remark"     ` // 备注
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` // 删除时间
}
