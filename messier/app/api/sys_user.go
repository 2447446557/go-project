package api

import (
	"messier/app/model"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type user struct {
	SystemBase
}

var User = new(user)

func (c *user) UserList(r *ghttp.Request) {
	var req *model.SysUserSearchReq
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	ret, err := service.SysUser.GetUserList(req)
	if err != nil {
		c.FailJsonExit(r, "获取用户列表数据失败")
	}

	c.SusJsonExit(r, g.Map{
		"total":       ret.Total,
		"currentPage": ret.Page,
		"userList":    ret.UserList,
	})
}

// Get 获取添加用户信息
func (c *user) Get(r *ghttp.Request) {
	roleListEntities, err := service.SysRole.GetRoleList()
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "获取角色数据失败")
	}

	c.SusJsonExit(r, g.Map{
		"roleList": roleListEntities,
	})
}

// AddUser 添加用户提交
func (c *user) AddUser(r *ghttp.Request) {
	var req *model.AddUserReq
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.SysUser.AddUser(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "添加用户成功")
}

// GetEditUser 获取编辑的用户
func (c *user) GetEditUser(r *ghttp.Request) {
	id := r.GetUint64("id")
	res, err := service.SysUser.GetEditUser(id)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, res)
}

// EditUser 编辑用户提交
func (c *user) EditUser(r *ghttp.Request) {
	var req *model.EditUserReq
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.SysUser.EditUser(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "修改管理员成功")
}

// UsersGet 获取用户信息列表
func (c *user) UsersGet(r *ghttp.Request) {
	ids := r.GetInts("ids")
	res, err := service.SysUser.GetUsers(ids)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, res)
}

// GetInfo 获取登陆用户信息
func (c *user) GetInfo(r *ghttp.Request) {
	userInfo := c.GetCurrentUser(r.Context())
	c.SusJsonExit(r, g.Map{
		"user": userInfo,
		//"roles":       rolesList,
		//"permissions": permissions,
	})
}

// GetRouters 获取用户菜单
func (c *user) GetRouters(r *ghttp.Request) {
	var menuList []service.UserMenus
	menuList, err := service.SysUser.GetAllMenus()
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	if menuList == nil {
		menuList = make([]service.UserMenus, 0)
	}
	adminMenus := make([]service.UserMenus, 0, len(menuList))
	//过滤非后台模块的菜单
	for _, v := range menuList {
		//if v.ModuleType == "sys_admin" {
		adminMenus = append(adminMenus, v)
		//}
	}
	c.SusJsonExit(r, adminMenus)
}

func (c *user) ResetUserPwd(r *ghttp.Request) {
	var req *model.SysUserResetPwdReq
	//获取参数
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	if err := service.SysUser.ResetUserPwd(req); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, "用户密码重置成功")
	}
}

func (c *user) ChangeUserStatus(r *ghttp.Request) {
	var req *model.SysUserStatusReq
	//获取参数
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	if err := service.SysUser.ChangeUserStatus(req); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, "用户状态设置成功")
	}
}

func (c *user) DeleteUser(r *ghttp.Request) {
	ids := r.GetInts("ids")
	if len(ids) > 0 {
		err := service.SysUser.DeleteUser(r.GetCtx(), ids)
		if err != nil {
			g.Log().Error(err)
			c.FailJsonExit(r, "删除失败")
		}
	} else {
		c.FailJsonExit(r, "删除失败，参数错误")
	}

	c.SusJsonExit(r, "删除成功")
}
