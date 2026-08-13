package dao

import (
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

const (
	// CtxKey 上下文变量存储键名，前后端系统共享
	CtxKey = "MessierContext"
)

// Context 请求上下文结构
type Context struct {
	Session *ghttp.Session // 当前Session管理对象
	User    *CtxUser       // 上下文用户信息
	Data    g.Map          // 自定KV变量，业务模块根据需要设置，不固定
}

// CtxUser 请求上下文中的用户信息
type CtxUser struct {
	Id         uint64 `json:"id"`         // 用户id
	UserName   string `json:"userName"`   // 用户名
	UserStatus uint   `json:"userStatus"` // 用户状态;0:禁用,1:正常,2:未验证
	IsAdmin    int    `json:"isAdmin"`    // 是否后台管理员 1 是  0   否
}

// GetUserId 获取登录用户id
func (ctxUser *CtxUser) GetUserId() (id uint64) {
	return ctxUser.Id
}
