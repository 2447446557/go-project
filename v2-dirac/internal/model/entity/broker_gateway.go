// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// BrokerGateway is the golang structure for table broker_gateway.
type BrokerGateway struct {
	BrokerId string `json:"brokerId" orm:"broker_id" ` // brokerID
	Gateway  string `json:"gateway"  orm:"gateway"   ` // 网关标识
}
