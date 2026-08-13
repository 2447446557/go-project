// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ControlStrategy is the golang structure for table control_strategy.
type ControlStrategy struct {
	Id            uint64      `json:"id"            orm:"id"             ` //
	StrategyId    string      `json:"strategyId"    orm:"strategy_id"    ` // 策略id
	Name          string      `json:"name"          orm:"name"           ` // 策略名称
	ExecutionTime *gtime.Time `json:"executionTime" orm:"execution_time" ` // 启用日期
	PlanStart     string      `json:"planStart"     orm:"plan_start"     ` // 开始时间
	PlanEnd       string      `json:"planEnd"       orm:"plan_end"       ` // 结束时间
	Param         string      `json:"param"         orm:"param"          ` // 参数
	Status        uint        `json:"status"        orm:"status"         ` // 状态
	RepeatMode    int         `json:"repeatMode"    orm:"repeat_mode"    ` // 重复模式(1:不重复，2:按年，3:按日，4:日出日落，5:按周)
	PlanFrequency string      `json:"planFrequency" orm:"plan_frequency" ` // 计划频次（周）
	Device        string      `json:"device"        orm:"device"         ` // 关联设备
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     ` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     ` //
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"     ` //
}
