// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ControlStrategyDevice is the golang structure of table dirac_control_strategy_device for DAO operations like Where/Data.
type ControlStrategyDevice struct {
	g.Meta     `orm:"table:dirac_control_strategy_device, do:true"`
	Id         interface{} //
	StrategyId interface{} //
	Device     interface{} //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
}
