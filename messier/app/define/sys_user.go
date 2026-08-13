package define

import "messier/app/model"

type UserName struct {
	UserName string `json:"userName" v:"required"` // 名称
}

type UserList struct {
	Total    int              `json:"total"`     // 总数
	Page     int              `json:"page"`      // 分页数
	UserList []*model.SysUser `json:"user_list"` // 用户列表
}

type UserDetail struct {
	UserInfo *model.SysUser `json:"userInfo"` // 用户列表
}
