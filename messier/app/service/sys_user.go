package service

import (
	"context"
	"errors"
	"fmt"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"
	comModel "messier/app/model/request"
	"messier/app/util/tools"
	"reflect"

	"github.com/gogf/gf/container/gset"
	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/util/gconv"
	"github.com/gogf/gf/util/grand"
	"github.com/mssola/user_agent"
)

type sysUser struct {
	NotCheckAuthAdminIds *gset.Set //无需验证权限的用户id
}

type UserMenu struct {
	*model.SysAuthRuleInfoRes
	Index     string `json:"index"`
	Name      string `json:"name"`
	MenuName  string `json:"menuName"`
	Component string `json:"component"`
	Path      string `json:"path"`
	Meta      struct {
		Icon  string `json:"icon"`
		Title string `json:"title"`
	} `json:"meta"`
	Hidden     bool `json:"hidden"`
	AlwaysShow bool `json:"alwaysShow"`
}

type UserMenus struct {
	UserMenu
	Children []UserMenus `json:"children"`
}

var (
	notCheckAuthAdminIds = g.Cfg().GetInterfaces("core.notCheckAuthAdminIds")
	SysUser              = &sysUser{
		NotCheckAuthAdminIds: gset.NewFrom(notCheckAuthAdminIds),
	}
)

// GetAdminUserByUsernamePassword 后台登陆验证
func (s *sysUser) GetAdminUserByUsernamePassword(ctx context.Context, req *model.LoginParamsReq) (user *model.LoginUserRes, err error) {
	user, err = s.GetUserByUsernamePassword(ctx, req)
	if err != nil {
		return
	}
	return
}

// GetUserByUsernamePassword 登陆验证
func (s *sysUser) GetUserByUsernamePassword(ctx context.Context, req *model.LoginParamsReq) (user *model.LoginUserRes, err error) {
	user, err = s.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return
	}
	if user == nil {
		return nil, gerror.New("账号密码错误")
	}
	//验证密码
	if tools.EncryptPassword(req.Password, user.UserSalt) != user.UserPassword {
		return nil, gerror.New("账号密码错误")
	}
	//账号状态
	if user.UserStatus == 0 {
		return nil, gerror.New("账号已被冻结")
	}
	return
}

// GetUserByUsername 通过用户名获取用户信息
func (s *sysUser) GetUserByUsername(ctx context.Context, userName string) (user *model.LoginUserRes, err error) {
	return dao.SysUser.FindByUsername(ctx, userName)
}

// UpdateLoginInfo 更新用户登录信息 保存登录日志
func (s *sysUser) UpdateLoginInfo(id uint64, username, ip, userAgent, msg, module string) {
	status := 0 //登录状态 0失败 1成功
	if id != 0 {
		//说明登录成功更新登录信息
		status = 1
		dao.SysUser.UpLoginInfo(id, ip)
	}
	//保存登录日志（异步）
	SysLoginLog.Invoke(&model.LoginLogParams{
		Status:    status,
		Username:  username,
		Ip:        ip,
		UserAgent: userAgent,
		Msg:       msg,
		Module:    module,
	})
}

// LoginLog 记录登录日志
func (s *sysUser) LoginLog(params *model.LoginLogParams) {
	ua := user_agent.New(params.UserAgent)
	browser, _ := ua.Browser()
	loginData := &model.SysLoginLog{
		LoginName:     params.Username,
		Ipaddr:        params.Ip,
		LoginLocation: tools.GetCityByIp(params.Ip),
		Browser:       browser,
		Os:            ua.OS(),
		Status:        params.Status,
		Msg:           params.Msg,
		LoginTime:     gtime.Now(),
		Module:        params.Module,
	}
	dao.SysLoginLog.SaveLog(loginData)
}

// GetAdminRole 获取用户角色
func (s *sysUser) GetAdminRole(userId uint64, allRoleList []*model.SysRole) (roles []*model.SysRole, err error) {
	var roleIds []uint
	roleIds, err = s.GetAdminRoleIds(userId)
	if err != nil {
		return
	}
	roles = make([]*model.SysRole, 0, len(allRoleList))
	for _, v := range allRoleList {
		for _, id := range roleIds {
			if id == v.Id {
				roles = append(roles, v)
			}
		}
		if len(roles) == len(roleIds) {
			break
		}
	}
	return
}

// GetAdminRoleIds 获取用户角色ids
func (s *sysUser) GetAdminRoleIds(userId uint64) (roleIds []uint, err error) {
	enforcer, e := Casbin.GetEnforcer()
	if e != nil {
		err = e
		return
	}
	//查询关联角色规则
	groupPolicy := enforcer.GetFilteredGroupingPolicy(0, gconv.String(userId))
	if len(groupPolicy) > 0 {
		roleIds = make([]uint, len(groupPolicy))
		//得到角色id的切片
		for k, v := range groupPolicy {
			roleIds[k] = gconv.Uint(v[1])
		}
	}
	return
}

func (s *sysUser) GetPermissions(roleIds []uint) ([]string, error) {
	//获取角色对应的菜单id
	enforcer, err := Casbin.GetEnforcer()
	if err != nil {
		return nil, err
	}
	menuIds := map[int64]int64{}
	for _, roleId := range roleIds {
		//查询当前权限
		gp := enforcer.GetFilteredPolicy(0, gconv.String(roleId))
		for _, p := range gp {
			mid := gconv.Int64(p[1])
			menuIds[mid] = mid
		}
	}
	//获取所有开启的按钮
	allButtons, err := Rule.GetIsButtonStatusList()
	userButtons := make([]string, 0, len(allButtons))
	for _, button := range allButtons {
		if _, ok := menuIds[gconv.Int64(button.Id)]; gstr.Equal(button.Condition, "nocheck") || ok {
			userButtons = append(userButtons, button.Name)
		}
	}
	return userButtons, nil
}

// GetAllMenus 获取用户所有菜单
// @Summary 获取用户所有菜单
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/user/getRouters [get]
func (s *sysUser) GetAllMenus() (menus []UserMenus, err error) {
	//获取所有开启的菜单
	var allMenus []*model.SysAuthRuleInfoRes
	allMenus, err = Rule.GetIsMenuStatusList()
	if err != nil {
		return
	}
	menus = make([]UserMenus, len(allMenus))
	for k, v := range allMenus {
		var menu UserMenu
		menu = s.setMenuData(menu, v)
		menus[k] = UserMenus{UserMenu: menu}
	}
	menus = s.GetMenusTree(menus, 0)
	return
}

func (s *sysUser) GetAdminMenusByRoleIds(roleIds []uint) (menus []UserMenus, err error) {
	//获取角色对应的菜单id
	enforcer, e := Casbin.GetEnforcer()
	if e != nil {
		err = e
		return
	}
	menuIds := map[int64]int64{}
	for _, roleId := range roleIds {
		//查询当前权限
		gp := enforcer.GetFilteredPolicy(0, fmt.Sprintf("%d", roleId))
		for _, p := range gp {
			mid := gconv.Int64(p[1])
			menuIds[mid] = mid
		}
	}
	//获取所有开启的菜单
	allMenus, err := Rule.GetIsMenuStatusList()
	if err != nil {
		return
	}
	menus = make([]UserMenus, 0, len(allMenus))
	for _, v := range allMenus {
		if _, ok := menuIds[gconv.Int64(v.Id)]; gstr.Equal(v.Condition, "nocheck") || ok {
			var roleMenu UserMenu
			roleMenu = s.setMenuData(roleMenu, v)
			menus = append(menus, UserMenus{UserMenu: roleMenu})
		}
	}
	menus = s.GetMenusTree(menus, 0)
	return
}

func (s *sysUser) GetMenusTree(menus []UserMenus, pid uint) []UserMenus {
	returnList := make([]UserMenus, 0, len(menus))
	for _, menu := range menus {
		if menu.Pid == pid {
			menu.Children = s.GetMenusTree(menus, menu.Id)
			returnList = append(returnList, menu)
		}
	}
	return returnList
}

func (s *sysUser) setMenuData(menu UserMenu, entity *model.SysAuthRuleInfoRes) UserMenu {
	menu = UserMenu{
		SysAuthRuleInfoRes: entity,
		Index:              entity.Name,
		Name:               gstr.UcFirst(entity.Path),
		MenuName:           entity.Title,
		Meta: struct {
			Icon  string `json:"icon"`
			Title string `json:"title"`
		}(struct {
			Icon  string
			Title string
		}{Icon: entity.Icon, Title: entity.Title}),
	}
	if entity.MenuType != 0 {
		menu.Component = entity.Component
		menu.Path = entity.Path
	} else {
		menu.Component = "Layout"
		menu.Path = "/" + entity.Path
	}
	if entity.AlwaysShow == 1 {
		menu.Hidden = false
	} else {
		menu.Hidden = true
	}
	if entity.AlwaysShow == 1 && entity.MenuType == 0 {
		menu.AlwaysShow = true
	} else {
		menu.AlwaysShow = false
	}
	return menu
}

// GetUsersRoleDept 获取多个用户角色信息
func (s *sysUser) GetUsersRoleDept(userList []*model.SysUser) ([]*model.SysUserRoleDeptRes, error) {
	allRoles, err := SysRole.GetRoleList()
	if err != nil {
		g.Log().Error(err)
		return nil, err
	}
	users := make([]*model.SysUserRoleDeptRes, len(userList))
	for k, u := range userList {
		users[k] = &model.SysUserRoleDeptRes{
			SysUser: u,
		}
		roles, err := s.GetAdminRole(u.Id, allRoles)
		if err != nil {
			g.Log().Error(err)
			return nil, err
		}
		for _, r := range roles {
			users[k].RoleInfo = append(users[k].RoleInfo, &struct {
				RoleId uint   `json:"roleId"`
				Name   string `json:"name"`
			}{RoleId: r.Id, Name: r.Name})
		}
	}
	return users, nil
}

// GetUserRoleDeptPost 获取某个用户对应的角色信息
func (s *sysUser) GetUserRoleDeptPost(user *model.SysUser) (*model.SysUserRoleDeptRes, error) {
	allRoles, err := SysRole.GetRoleList()
	if err != nil {
		g.Log().Error(err)
		return nil, err
	}
	userData := &model.SysUserRoleDeptRes{
		SysUser: user,
	}
	//角色
	roles, err := s.GetAdminRole(user.Id, allRoles)
	if err != nil {
		g.Log().Error(err)
		return nil, err
	}
	for _, r := range roles {
		userData.RoleInfo = append(userData.RoleInfo, &struct {
			RoleId uint   `json:"roleId"`
			Name   string `json:"name"`
		}{RoleId: r.Id, Name: r.Name})
	}
	return userData, nil
}

// GetUserList 获取用户列表
// @Summary 获取用户列表
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param phonenumber query string false "手机号" example(18666662005)
// @Param status query string false "状态 0 停用 1 正常"      example(1)
// @Param userName query string false "用户名或昵称"      example(demo)
// @Param beginTime query string false "开始时间" example(2022-10-01)
// @Param endTime query string false "结束时间" example(2022-11-01)
// @Param pageNum query integer false "页数" example(1)
// @Param pageNum query integer false "每页数量" example(10)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/userList [get]
func (s *sysUser) GetUserList(req *model.SysUserSearchReq) (ret define.UserList, err error) {
	if req.PageSize == 0 {
		req.PageSize = comModel.PageSize
	}
	userModel := dao.SysUser.M
	if req.KeyWords != "" {
		keyWords := "%" + req.KeyWords + "%"
		userModel = userModel.Where("user_name like ?", keyWords)
	}
	if req.Status != "" {
		userModel = userModel.Where("user_status", gconv.Int(req.Status))
	}
	if req.BeginTime != "" {
		userModel = userModel.Where("created_at >=?", gtime.New(req.BeginTime).StartOfDay())
	}
	if req.EndTime != "" {
		userModel = userModel.Where("created_at <=?", gtime.New(req.EndTime).EndOfDay())
	}
	total, err := userModel.Count()
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取总行数失败")
		return
	}
	if req.PageNum == 0 {
		req.PageNum = 1
	}
	page := req.PageNum
	var userList []*model.SysUser
	err = userModel.FieldsEx(dao.SysUser.Columns.UserPassword, dao.SysUser.Columns.UserSalt).
		Page(page, req.PageSize).Order("id asc").Scan(&userList)
	ret = define.UserList{
		Total:    total,
		Page:     page,
		UserList: userList,
	}
	return ret, err
}

// AddUser 新增用户
// @Summary 新增用户
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param userName formData string true "用户名"      example(demo999)
// @Param password formData string true "用户密码" example(123456)
// @Param isAdmin formData integer true "是否为管理员" example(1)
// @Param remark formData string false "备注" example(“”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/addUser [post]
func (s *sysUser) AddUser(req *model.AddUserReq) (err error) {
	req.UserSalt = grand.S(10)
	req.Password = tools.EncryptPassword(req.Password, req.UserSalt)
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		Model := dao.SysUser.TX(tx)
		if i, _ := Model.Where("user_name=?", req.UserName).Count(); i != 0 {
			err = gerror.New("用户名已经存在")
			return err
		}
		userData := new(model.SysUser)
		userData.UserName = req.UserName
		//userData.DeptId = req.DeptId
		userData.UserStatus = req.Status
		userData.UserSalt = req.UserSalt
		userData.UserPassword = req.Password
		userData.Remark = req.Remark
		userData.IsAdmin = req.IsAdmin

		err = dao.SysUser.Add(userData, tx)
		return err
	})
	return err
}

// AddUserRole 添加用户角色信息
func (s *sysUser) AddUserRole(roleIds interface{}, userId int64) (err error) {
	enforcer, e := Casbin.GetEnforcer()
	if e != nil {
		err = e
		return
	}
	rule := gconv.Ints(roleIds)
	for _, v := range rule {
		_, err = enforcer.AddGroupingPolicy(fmt.Sprintf("%d", userId), fmt.Sprintf("%d", v))
		if err != nil {
			return
		}
	}
	return
}

// GetUserInfoById 通过Id获取用户信息
func (s *sysUser) GetUserInfoById(id uint64, withPwd ...bool) (user *model.SysUser, err error) {
	if len(withPwd) > 0 && withPwd[0] {
		//用户用户信息
		err = dao.SysUser.Where(dao.SysUser.Columns.Id, id).Scan(&user)
	} else {
		//用户用户信息
		err = dao.SysUser.Where(dao.SysUser.Columns.Id, id).
			FieldsEx(dao.SysUser.Columns.UserPassword, dao.SysUser.Columns.UserSalt).Scan(&user)
	}
	if err != nil {
		g.Log().Error(err)
		return nil, errors.New("获取用户数据失败")
	}
	return
}

// GetEditUser 获取要修改的用户信息
// @Summary 获取要修改的用户信息
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param id query integer true "用户id"      example(1)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/getEditUser [get]
func (s *sysUser) GetEditUser(id uint64) (*define.UserDetail, error) {
	userData, err := s.GetUserInfoById(id)
	if err != nil {
		g.Log().Error(err)
		return nil, errors.New("获取用户数据失败")
	}
	res := &define.UserDetail{
		UserInfo: userData,
	}
	return res, nil
}

// EditUser 修改用户信息
// @Summary 修改用户信息
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param userId formData integer true "用户Id"      example(admin)
// @Param status formData integer true "状态"      example(1)
// @Param isAdmin formData integer true "是否是管理员"      example(1)
// @Param remark formData string false "备注" example(“”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/editUser [put]
func (s *sysUser) EditUser(req *model.EditUserReq) (err error) {
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		//保存管理员信息
		var userData *model.SysUser
		err = dao.SysUser.Where("id", req.UserId).Scan(&userData)
		if err != nil || userData == nil {
			err = gerror.New("获取用户信息失败")
			return err
		}
		//userData.DeptId = req.DeptId
		userData.UserStatus = req.Status
		userData.Remark = req.Remark
		userData.IsAdmin = req.IsAdmin

		err = dao.SysUser.Edit(userData, tx)
		return err
	})
	return err
}

// EditUserRole 修改用户角色信息
func (s *sysUser) EditUserRole(roleIds interface{}, userId int) (err error) {
	enforcer, e := Casbin.GetEnforcer()
	if e != nil {
		err = e
		return
	}
	rule := gconv.Ints(roleIds)
	//删除用户旧角色信息
	enforcer.RemoveFilteredGroupingPolicy(0, fmt.Sprintf("%d", userId))
	for _, v := range rule {
		_, err = enforcer.AddGroupingPolicy(fmt.Sprintf("%d", userId), fmt.Sprintf("%d", v))
		if err != nil {
			return
		}
	}
	return
}

// ResetUserPwd 重置用户密码
// @Summary 重置用户密码
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param userId formData integer true "用户id"      example(3)
// @Param password formData string true "密码"      example(123456)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/resetUserPwd [post]
func (s *sysUser) ResetUserPwd(req *model.SysUserResetPwdReq) error {
	salt := grand.S(10)
	password := tools.EncryptPassword(req.Password, salt)
	_, err := dao.SysUser.Where("id = ?", req.Id).Update(g.Map{
		dao.SysUser.Columns.UserSalt:     salt,
		dao.SysUser.Columns.UserPassword: password,
	})
	return err
}

// ChangeUserStatus 修改用户状态
// @Summary 修改用户状态
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param userId formData integer true "用户id"      example(3)
// @Param status formData integer true "用户状态"      example(1)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/changeUserStatus [post]
func (s *sysUser) ChangeUserStatus(req *model.SysUserStatusReq) error {
	_, err := dao.SysUser.Where("id = ?", req.Id).Update(g.Map{
		dao.SysUser.Columns.UserStatus: req.UserStatus,
	})
	return err
}

// DeleteUser 删除用户信息
// @Summary 删除用户
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param ids formData array true "id数组"      example()
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/deleteUser [delete]
func (s *sysUser) DeleteUser(ctx context.Context, ids []int) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
		_, err := dao.SysUser.Ctx(ctx).TX(tx).Where(dao.SysUser.Columns.Id+" in(?)", ids).Delete()
		return err
	})
}

// SetAvatar 修改用户头像
//func (s *sysUser) SetAvatar(userId uint64, avatarUrl string) error {
//	_, err := dao.SysUser.Where("id = ?", userId).Unscoped().Update(g.Map{
//		dao.SysUser.Columns.Avatar: avatarUrl,
//	})
//	return err
//}

// ProfileEdit 修改个人资料
func (s *sysUser) ProfileEdit(req *model.ProfileUpReq) error {
	_, err := dao.SysUser.Where("id = ?", req.UserId).Unscoped().Update(req)
	return err
}

// ProfileUpdatePwd 修改个人密码
func (s *sysUser) ProfileUpdatePwd(req *model.ProfileUpdatePwdReq) error {
	userInfo, err := s.GetUserInfoById(req.UserId, true)
	if err != nil {
		return err
	}
	oldPassword := tools.EncryptPassword(req.OldPassword, userInfo.UserSalt)
	if oldPassword != userInfo.UserPassword {
		return errors.New("原始密码错误!")
	}
	salt := grand.S(10)
	newPassword := tools.EncryptPassword(req.NewPassword, salt)
	_, err = dao.SysUser.Where("id = ?", req.UserId).Unscoped().Update(g.Map{
		dao.SysUser.Columns.UserSalt:     salt,
		dao.SysUser.Columns.UserPassword: newPassword,
	})
	return err
}

// GetDataWhere 获取数据权限判断条件
func (s *sysUser) GetDataWhere(userInfo *dao.CtxUser, entity interface{}) (where g.Map, err error) {
	whereJustMe := g.Map{} //本人数据权限
	t := reflect.TypeOf(entity)
	for i := 0; i < t.Elem().NumField(); i++ {
		if t.Elem().Field(i).Name == "CreatedBy" {
			//若存在用户id的字段，则生成判断数据权限的条件
			//1、获取当前用户所属角色
			allRoles := ([]*model.SysRole)(nil)
			allRoles, err = SysRole.GetRoleList()
			if err != nil {
				return nil, err
			}
			roles := ([]*model.SysRole)(nil)
			roles, err = s.GetAdminRole(userInfo.Id, allRoles)
			if err != nil {
				return nil, err
			}
			//2获取角色对应数据权限
			deptIdArr := gset.New()
			for _, role := range roles {
				switch role.DataScope {
				case 1: //全部数据权限
					return
				case 2: //自定数据权限
					return
				case 5: //仅本人数据权限
					whereJustMe = g.Map{"user.id": userInfo.Id}
				default:
					return
				}
			}
			if deptIdArr.Size() > 0 {
				where = g.Map{"user.dept_id": deptIdArr.Slice()}
			} else if len(whereJustMe) > 0 {
				where = whereJustMe
			}
		}
	}
	return
}

// GetUsers 通过用户ids查询多个用户信息
func (s *sysUser) GetUsers(ids []int) (users []*model.SysUserRes, err error) {
	if len(ids) == 0 {
		return
	}
	idsSet := gset.NewIntSetFrom(ids).Slice()
	err = dao.SysUser.Where(dao.SysUser.Columns.Id+" in(?)", idsSet).Fields(model.SysUserRes{}).
		Order(dao.SysUser.Columns.Id + " ASC").Scan(&users)
	return
}
