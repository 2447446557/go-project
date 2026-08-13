package api

import (
	"context"
	"messier/app/dao"
	"messier/app/service"
	"messier/app/util/zcache/api"
)

type SystemBase struct {
	api.CommonBase
}

// GetCurrentUser 获取当前登陆用户信息
// @Summary 获取当前登陆用户信息
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=dao.CtxUser} "成功返回"
// @Router /system/user/getInfo [get]
func (c *SystemBase) GetCurrentUser(ctx context.Context) *dao.CtxUser {
	context := service.Context.Get(ctx)
	if context == nil {
		return nil
	}
	return context.User
}
