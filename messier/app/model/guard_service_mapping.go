package model

import (
	"github.com/gogf/gf/os/gtime"
)

// GuardServiceMapping 服务与设备节点映射
type GuardServiceMapping struct {
	Id         int         `json:"id"         orm:"id"         description:"映射ID"`
	ServiceId  int         `json:"serviceId"  orm:"service_id"  description:"服务ID"`
	Address    int         `json:"address"    orm:"address"    description:"Modbus寄存器地址"`
	NodeId     int         `json:"nodeId"     orm:"node_id"     description:"设备节点ID"`
	Field      string      `json:"field"      orm:"field"      description:"设备字段名"`
	CreateTime *gtime.Time `json:"createTime" orm:"create_time" description:"创建时间"`
	UpdateTime *gtime.Time `json:"updateTime" orm:"update_time" description:"更新时间"`
}

// GuardServiceMappingResp 服务与设备节点映射响应（包含节点名称、字段名称和当前值）
type GuardServiceMappingResp struct {
	Id         int         `json:"id"         description:"映射ID"`
	ServiceId  int         `json:"serviceId"  description:"服务ID"`
	CollId     int         `json:"collId"     description:"采集组ID"`
	Address    int         `json:"address"    description:"Modbus寄存器地址"`
	NodeId     int         `json:"nodeId"     description:"设备节点ID"`
	Field      string      `json:"field"      description:"设备字段名"`
	NodeName   string      `json:"nodeName"   description:"节点名称"`
	FieldName  string      `json:"fieldName"  description:"字段名称"`
	Value      interface{} `json:"value"      description:"当前值"`
	CreateTime *gtime.Time `json:"createTime" description:"创建时间"`
	UpdateTime *gtime.Time `json:"updateTime" description:"更新时间"`
}

// GuardServiceMappingReq 服务与设备节点映射请求参数
type GuardServiceMappingReq struct {
	Id        int    `json:"id" description:"映射ID"`
	ServiceId int    `json:"serviceId"  description:"服务ID"       v:"required#服务ID不能为空"`
	Address   int    `json:"address"    description:"Modbus寄存器地址" v:"required#寄存器地址不能为空"`
	NodeId    uint   `json:"nodeId"     description:"设备节点ID"     v:"required#设备节点ID不能为空"`
	Field     string `json:"field"      description:"设备字段名"      v:"required#设备字段名不能为空"`
}
