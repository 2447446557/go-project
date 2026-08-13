// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ControlStrategy is the golang structure of table dirac_control_strategy for DAO operations like Where/Data.
type ControlStrategy struct {
	g.Meta        `orm:"table:dirac_control_strategy, do:true"`
	Id            interface{} //
	StrategyId    interface{} // 策略id
	Name          interface{} // 策略名称
	ExecutionTime *gtime.Time // 启用日期
	PlanStart     interface{} // 开始时间
	PlanEnd       interface{} // 结束时间
	Param         interface{} // 参数
	Status        interface{} // 状态
	RepeatMode    interface{} // 重复模式(1:不重复，2:按年，3:按日，4:日出日落，5:按周)
	PlanFrequency interface{} // 计划频次（周）
	Device        interface{} // 关联设备
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
	DeletedAt     *gtime.Time //
}
