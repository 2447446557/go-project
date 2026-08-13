package model

import "time"

// GuardService 服务管理表
type GuardService struct {
	Id          int       `orm:"id,omitempty"    json:"id,omitempty"` // 服务ID
	Name        string    `orm:"name"  json:"name"`                   // 服务名称
	Type        string    `orm:"type"  json:"type"`                   // 服务类型 (modbusTcp)
	Port        int       `orm:"port"  json:"port"`                   // 端口号
	Status      int       `orm:"status" json:"status"`                // 状态 1:启用 2:停用
	Description string    `orm:"description" json:"description"`      // 服务描述
	CreateTime  time.Time `orm:"create_time" json:"create_time"`      // 创建时间
	UpdateTime  time.Time `orm:"update_time" json:"update_time"`      // 更新时间
}

// GuardServiceAddReq 添加服务请求
type GuardServiceAddReq struct {
	Name        string `json:"name" v:"required#服务名称不能为空"`
	Type        string `json:"type" v:"required|in:modbusTcp#服务类型不能为空|当前仅支持modbusTcp类型"`
	Port        int    `json:"port" v:"required|min:1|max:65535#端口号不能为空|端口号最小为1|端口号最大为65535"`
	Description string `json:"description"`
}

// GuardServiceModifyReq 修改服务请求
type GuardServiceModifyReq struct {
	Id          int    `json:"id" v:"required|min:1#服务ID必填|服务ID最小为1"`
	Name        string `json:"name" v:"required#服务名称不能为空"`
	Type        string `json:"type" v:"required|in:modbusTcp#服务类型不能为空|当前仅支持modbusTcp类型"`
	Port        int    `json:"port" v:"required|min:1|max:65535#端口号不能为空|端口号最小为1|端口号最大为65535"`
	Description string `json:"description"`
}

// GuardServiceDeleteReq 删除服务请求
type GuardServiceDeleteReq struct {
	Id int `json:"id" v:"required|min:1#服务ID必填|服务ID最小为1"`
}

// GuardServiceStatusReq 设置服务状态请求
type GuardServiceStatusReq struct {
	Id     int `json:"id" v:"required|min:1#服务ID必填|服务ID最小为1"`
	Status int `json:"status" v:"required|in:1,2#状态不能为空|状态只能为1或2"`
}

// GuardServiceSearchReq 服务搜索请求
type GuardServiceSearchReq struct {
	PageNum   int    `json:"pageNum"`
	PageSize  int    `json:"pageSize"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Status    int    `json:"status"`
	BeginTime string `json:"beginTime"`
	EndTime   string `json:"endTime"`
}
