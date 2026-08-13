// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ControlStrategyCondition is the golang structure for table control_strategy_condition.
type ControlStrategyCondition struct {
	Id               string      `json:"id"               orm:"id"                ` // ID
	StrategyId       string      `json:"strategyId"       orm:"strategy_id"       ` // 策略ID
	Preconditions    string      `json:"preconditions"    orm:"preconditions"     ` // 前置条件
	ExecuteFrequency int         `json:"executeFrequency" orm:"execute_frequency" ` // 执行频次（时间 单位为s）
	JudgingCondition int         `json:"judging_condition"`                         // 判断条件
	CreateBy         string      `json:"createBy"         orm:"create_by"         ` // 创建人
	UpdateBy         string      `json:"updateBy"         orm:"update_by"         ` // 更新人
	CreateTime       *gtime.Time `json:"createTime"       orm:"create_time"       ` // 创建时间
	UpdateTime       *gtime.Time `json:"updateTime"       orm:"update_time"       ` // 更新时间
	DelFlag          int         `json:"delFlag"          orm:"del_flag"          ` // 是否删除
}
