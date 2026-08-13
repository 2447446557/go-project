// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ControlStrategyDevice is the golang structure for table control_strategy_device.
type ControlStrategyDevice struct {
	Id         uint        `json:"id"         orm:"id"          ` //
	StrategyId string      `json:"strategyId" orm:"strategy_id" ` //
	Device     string      `json:"device"     orm:"device"      ` //
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  ` //
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  ` //
}
