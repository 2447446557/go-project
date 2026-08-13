// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ControlStrategyTime is the golang structure of table dirac_control_strategy_time for DAO operations like Where/Data.
type ControlStrategyTime struct {
	g.Meta       `orm:"table:dirac_control_strategy_time, do:true"`
	Id           interface{} //
	StrategyId   interface{} //
	DayStartTime interface{} // 开启时间
	DayEndTime   interface{} // 关闭时间
	StartType    interface{} // 开启类型(beforeSunrise:日出前，afterSunrise:日出后，beforeSundown:日落前，afterSundown:日落后)
	EndType      interface{} // 关闭类型(beforeSunrise:日出前，afterSunrise:日出后，beforeSundown:日落前，afterSundown:日落后)
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
	DeletedAt    *gtime.Time //
}
