// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ControlStrategyTime is the golang structure for table control_strategy_time.
type ControlStrategyTime struct {
	Id           uint64      `json:"id"           orm:"id"             ` //
	StrategyId   string      `json:"strategyId"   orm:"strategy_id"    ` //
	DayStartTime string      `json:"dayStartTime" orm:"day_start_time" ` // 开启时间
	DayEndTime   string      `json:"dayEndTime"   orm:"day_end_time"   ` // 关闭时间
	StartType    string      `json:"startType"    orm:"start_type"     ` // 开启类型(beforeSunrise:日出前，afterSunrise:日出后，beforeSundown:日落前，afterSundown:日落后)
	EndType      string      `json:"endType"      orm:"end_type"       ` // 关闭类型(beforeSunrise:日出前，afterSunrise:日出后，beforeSundown:日落前，afterSundown:日落后)
	Param        string      `json:"param"`                              //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"     ` //
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"     ` //
}
