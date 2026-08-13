// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ControlStrategyCondition is the golang structure of table dirac_control_strategy_condition for DAO operations like Where/Data.
type ControlStrategyCondition struct {
	g.Meta           `orm:"table:dirac_control_strategy_condition, do:true"`
	Id               interface{} // ID
	StrategyId       interface{} // 策略ID
	Preconditions    interface{} // 前置条件
	ExecuteFrequency interface{} // 执行频次（时间 单位为s）
	CreateBy         interface{} // 创建人
	UpdateBy         interface{} // 更新人
	CreateTime       *gtime.Time // 创建时间
	UpdateTime       *gtime.Time // 更新时间
	DelFlag          interface{} // 是否删除
}
