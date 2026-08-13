// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Manufacturer is the golang structure for table manufacturer.
type Manufacturer struct {
	Id        int         `json:"id"        orm:"id"         ` // 生产厂家ID
	Name      string      `json:"name"      orm:"name"       ` // 厂家名称
	Flag      string      `json:"flag"      orm:"flag"       ` // 厂家标识
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` // 删除时间
}
