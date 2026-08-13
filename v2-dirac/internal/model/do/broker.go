// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Broker is the golang structure of table dirac_broker for DAO operations like Where/Data.
type Broker struct {
	g.Meta   `orm:"table:dirac_broker, do:true"`
	Id       interface{} // ID
	Name     interface{} // Broker名称
	ClientID interface{} // mqttClientID
	Ip       interface{} // broker请求地址
	Port     interface{} // 端口号
	Location interface{} // 安装位置
}
