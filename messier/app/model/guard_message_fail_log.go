package model

import "github.com/gogf/gf/os/gtime"

// GuardMessageFailLog is the golang structure for table guard_message_fail_log.
type GuardMessageFailLog struct {
	CommName  string      `orm:"comm_name"  json:"comm_name"`  // 通讯名称
	CommType  string      `orm:"comm_type"  json:"comm_type"`  // 通讯类型
	CollName  string      `orm:"coll_name"  json:"coll_name"`  // 采集串口名
	NodeName  string      `orm:"node_name"  json:"node_name"`  // 采集站号
	Request   string      `orm:"request"    json:"request"`    // 请求
	Response  string      `orm:"response"   json:"response"`   // 返回
	Channel   string      `orm:"channel"    json:"channel"`    // channel
	CreatedAt *gtime.Time `orm:"created_at" json:"created_at"` // 时间
}
