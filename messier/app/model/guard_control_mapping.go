package model

import (
	"time"
)

// GuardControlMapping 控制映射模型
type GuardControlMapping struct {
	Id          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	ServiceId   int       `json:"serviceId" gorm:"column:service_id;not null;comment:服务ID"`
	Address     int       `json:"address" gorm:"not null;comment:控制寄存器地址（30000起）"`
	NodeId      int       `json:"nodeId" gorm:"column:node_id;not null;comment:控制目标设备节点ID"`
	Field       string    `json:"field" gorm:"not null;comment:控制字段名"`
	Want        string    `json:"want" gorm:"comment:期望值"`
	Type        string    `json:"type" gorm:"not null;default:input;comment:控制类型"`
	Cmd         string    `json:"cmd" gorm:"type:text;comment:控制指令"`
	Description string    `json:"description" gorm:"comment:描述"`
	Status      int       `json:"status" gorm:"not null;default:1;comment:状态"`
	CreateTime  time.Time `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime  time.Time `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
}

// TableName 指定表名
func (GuardControlMapping) TableName() string {
	return "guard_control_mapping"
}

// GuardControlMappingReq 控制映射请求模型
type GuardControlMappingReq struct {
	Id          int    `json:"id"`
	ServiceId   int    `json:"serviceId" v:"required#服务ID不能为空"`
	Address     int    `json:"address" v:"required#控制地址不能为空"`
	NodeId      int    `json:"nodeId" v:"required#设备节点ID不能为空"`
	Field       string `json:"field" v:"required#控制字段不能为空"`
	Want        string `json:"want"`
	Type        string `json:"type" v:"required#控制类型不能为空"`
	Cmd         string `json:"cmd"`
	Description string `json:"description"`
	Status      int    `json:"status"`
}

// GuardControlMappingSearchReq 控制映射搜索请求模型
type GuardControlMappingSearchReq struct {
	ServiceId int    `json:"serviceId"`
	NodeId    int    `json:"nodeId"`
	Field     string `json:"field"`
	Type      string `json:"type"`
	Status    int    `json:"status"`
	PageNum   int    `json:"pageNum"`
	PageSize  int    `json:"pageSize"`
}

// GuardControlMappingAddReq 添加控制映射请求模型
type GuardControlMappingAddReq struct {
	ServiceId   int    `json:"serviceId" v:"required#服务ID不能为空"`
	Address     int    `json:"address" v:"required#控制地址不能为空"`
	NodeId      int    `json:"nodeId" v:"required#设备节点ID不能为空"`
	Field       string `json:"field" v:"required#控制字段不能为空"`
	Want        string `json:"want"`
	Type        string `json:"type" v:"required#控制类型不能为空"`
	Cmd         string `json:"cmd"`
	Description string `json:"description"`
	Status      int    `json:"status"`
}

// GuardControlMappingModifyReq 修改控制映射请求模型
type GuardControlMappingModifyReq struct {
	Id          int    `json:"id" v:"required#ID不能为空"`
	ServiceId   int    `json:"serviceId" v:"required#服务ID不能为空"`
	Address     int    `json:"address" v:"required#控制地址不能为空"`
	NodeId      int    `json:"nodeId" v:"required#设备节点ID不能为空"`
	Field       string `json:"field" v:"required#控制字段不能为空"`
	Want        string `json:"want"`
	Type        string `json:"type" v:"required#控制类型不能为空"`
	Cmd         string `json:"cmd"`
	Description string `json:"description"`
	Status      int    `json:"status"`
}

// GuardControlMappingDeleteReq 删除控制映射请求模型
type GuardControlMappingDeleteReq struct {
	Id int `json:"id" v:"required#ID不能为空"`
}

// GuardControlMappingStatusReq 控制映射状态请求模型
type GuardControlMappingStatusReq struct {
	Id     int `json:"id" v:"required#ID不能为空"`
	Status int `json:"status" v:"required#状态不能为空"`
}
