// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// BrokerGateway is the golang structure of table dirac_broker_gateway for DAO operations like Where/Data.
type BrokerGateway struct {
	g.Meta   `orm:"table:dirac_broker_gateway, do:true"`
	BrokerId interface{} // brokerID
	Gateway  interface{} // 网关标识
}
