// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// BrokerSubscription is the golang structure of table dirac_broker_subscription for DAO operations like Where/Data.
type BrokerSubscription struct {
	g.Meta       `orm:"table:dirac_broker_subscription, do:true"`
	Subscription interface{} // 订阅的主题
}
