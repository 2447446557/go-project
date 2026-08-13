package model

import (
	"messier/app/model/internal"
)

type ReportRule internal.ReportRule

// RuleList 上报规则列表
type RuleList struct {
	Id           int          `json:"id"`
	Name         string       `json:"name"`
	Status       int          `json:"status"`
	Internal     int          `json:"internal"`     // 上报间隔，默认1小时
	Threshold    []*Threshold `json:"threshold"`    // 上报阈值范围
	ChangeFields string       `json:"changeFields"` // 值变化上报字段
}

// RuleAddReq 添加上报规则
type RuleAddReq struct {
	Name         string       `json:"name" v:"required#上报规则名称不能为空"`
	Internal     int          `json:"internal" v:"min:5#上报间隔最小为5s" dc:"上报间隔"`
	Threshold    []*Threshold `json:"threshold" dc:"阈值范围"`
	ChangeFields string       `json:"changeFields" dc:"值变化上报字段"`
}

// RuleEditReq 修改上报规则
type RuleEditReq struct {
	Id           int          `json:"id" v:"required|min:1#上报规则ID必填|上报规则ID最小为1"`
	Name         string       `json:"name" v:"required#上报规则名称不能为空"`
	Internal     int          `json:"internal" dc:"上报间隔"`
	Threshold    []*Threshold `json:"threshold" dc:"上报的阈值范围"`
	ChangeFields string       `json:"changeFields" dc:"值变化上报字段"`
}

// RuleIdReq
type RuleIdReq struct {
	Id int `json:"id" v:"required|min:1#上报规则ID必填|上报规则ID最小为1"`
}

type RuleStatusReq struct {
	Id     int `json:"id" v:"required|min:1#上报规则ID必填|上报规则ID最小为1"`
	Status int `json:"status" v:"required|between:0,1#状态值必填|状态值只能为0或1；0为关闭，1为开启"`
}

// IncludeDeviceReq 关联设备
type IncludeDeviceReq struct {
	Id      int       `json:"id" v:"required|min:1#上报规则ID必填|上报规则ID最小为1"`
	Devices []*Device `json:"devices"`
}

type DeviceList struct {
	Associated   []*Device `json:"associated"`
	Unassociated []*Device `json:"unassociated"`
}

type Device struct {
	Id     int    `json:"id"`
	CollId int    `json:"collId"`
	Name   string `json:"name"`
}

type ReportRuleAdd struct {
	Internal   int    `orm:"internal"    json:"internal"`
	Threshold  []byte `orm:"threshold"   json:"threshold"`
	Variation  string `orm:"variation"   json:"variation"`
	Devices    string `orm:"devices"     json:"devices"`
	Name       string `orm:"name"        json:"name"`
	CreateTime string `orm:"create_time" json:"createTime"`
	UpdateTime string `orm:"update_time" json:"updateTime"`
	Status     int    `orm:"status"      json:"status"`
}

// Threshold type 1大于、2小于 、3等于、4不等、5大于等于、6小于等于、7全闭区间、8左闭右开区间、9左开右闭区间、10全开区间
type Threshold struct {
	Field    string `json:"field"`
	Type     int    `json:"type"`
	MinValue string `json:"minValue"`
	MaxValue string `json:"maxValue"`
}
