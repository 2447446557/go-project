package api

import (
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type userProfile struct {
	SystemBase
}

var UserProfile = new(userProfile)

// Profile 获取个人信息
func (c *userProfile) Profile(r *ghttp.Request) {
	//获取用户信息
	user, err := service.SysUser.GetUserInfoById(c.GetCurrentUser(r.GetCtx()).GetUserId())
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	userInfo, err := service.SysUser.GetUserRoleDeptPost(user)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, userInfo)
}

// Edit 修改个人信息
func (c *userProfile) Edit(r *ghttp.Request) {
	var req *model.ProfileUpReq
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	req.UserId = c.GetCurrentUser(r.GetCtx()).GetUserId()
	if err := service.SysUser.ProfileEdit(req); err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "修改成功")
}

// UpdatePwd 修改密码
func (c *userProfile) UpdatePwd(r *ghttp.Request) {
	var req *model.ProfileUpdatePwdReq
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	req.UserId = c.GetCurrentUser(r.GetCtx()).GetUserId()
	if err := service.SysUser.ProfileUpdatePwd(req); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, "修改成功")
	}
}
