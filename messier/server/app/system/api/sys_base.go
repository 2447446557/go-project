package api

import (
	"context"
	"messier-server/app/common/api"
	"messier-server/app/system/dao"
	"messier-server/app/system/service"
)

type SystemBase struct {
	api.CommonBase
}

// GetCurrentUser 获取当前登陆用户信息
func (c *SystemBase) GetCurrentUser(ctx context.Context) *dao.CtxUser {
	context := service.Context.Get(ctx)
	if context == nil {
		return nil
	}
	return context.User
}
