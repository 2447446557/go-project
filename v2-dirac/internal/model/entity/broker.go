// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Broker is the golang structure for table broker.
type Broker struct {
	Id       string `json:"id"       orm:"id"       ` // ID
	Name     string `json:"name"     orm:"name"     ` // Broker名称
	ClientID string `json:"clientID" orm:"clientID" ` // mqttClientID
	Ip       string `json:"ip"       orm:"ip"       ` // broker请求地址
	Port     uint   `json:"port"     orm:"port"     ` // 端口号
	Location string `json:"location" orm:"location" ` // 安装位置
}
