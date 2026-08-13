package service

import (
	"messier/app/dao"
	"messier/app/model"
	"messier/app/util/zcache"

	"github.com/gogf/gf/frame/gmvc"
	"github.com/gogf/gf/util/gconv"
)

type rule struct {
}

var Rule = new(rule)

// GetIsMenuStatusList 获取isMenu=0|1且status=1的菜单列表
func (s *rule) GetIsMenuStatusList() ([]*model.SysAuthRuleInfoRes, error) {
	list, err := s.GetMenuList()
	if err != nil {
		return nil, err
	}
	var gList = make([]*model.SysAuthRuleInfoRes, 0, len(list))
	for _, v := range list {
		if (v.MenuType == 0 || v.MenuType == 1) && v.Status == 1 {
			gList = append(gList, v)
		}
	}
	return gList, nil
}

//获取所有菜单
func (s *rule) GetMenuList() (list []*model.SysAuthRuleInfoRes, err error) {
	cache := zcache.Cache.New()
	//从缓存获取
	iList := cache.Get(zcache.SysAuthMenu)
	if iList != nil {
		err = gconv.Struct(iList, &list)
		return
	}
	//从数据库获取
	list, err = dao.SysAuthRule.GetMenuList()
	if err != nil || list == nil {
		return
	}
	//缓存菜单
	cache.Set(zcache.SysAuthMenu, list, 0, zcache.SysAuthTag)
	return
}

// GetMenuListSearch 获取菜单列表树
// @Summary 获取菜单列表树
// @X-module  {"name": "system"}
// @Tags 菜单,20221102NEW
// @Accept json
// @Produce  json
// @Param status query string false "状态 0 停用 1 正常"      example(1)
// @Param menuName query string false "菜单名称" example(“系统”)
// @Success 0 {object} 	response.Response{data=[]model.SysAuthRuleInfoRes} "成功返回"
// @Router /system/auth/menuList [get]
func (s *rule) GetMenuListSearch(req *model.SysAuthRuleReqSearch) (list []*model.SysAuthRuleInfoRes, err error) {
	list, err = dao.SysAuthRule.Scope(func(m gmvc.M) gmvc.M {
		if req != nil && !req.IsEmpty() {
			if req.Title != "" {
				m = m.Where("title like ?", "%"+req.Title+"%")
			}

			if req.Status != "" {
				m = m.Where("status = ?", req.Status)
			}
		}
		return m
	}).GetMenuList()
	if err != nil || list == nil {
		return
	}
	return
}

func (s *rule) GetMenuListTree(pid uint, list []*model.SysAuthRuleInfoRes) []*model.SysAuthRuleTreeRes {
	tree := make([]*model.SysAuthRuleTreeRes, 0, len(list))
	for _, menu := range list {
		if menu.Pid == pid {
			t := &model.SysAuthRuleTreeRes{
				SysAuthRuleInfoRes: menu,
			}
			child := s.GetMenuListTree(menu.Id, list)
			if child != nil {
				t.Children = child
			}
			tree = append(tree, t)
		}
	}
	return tree
}

// GetIsButtonStatusList 获取所有按钮isMenu=2 且status=1的菜单列表
func (s *rule) GetIsButtonStatusList() ([]*model.SysAuthRuleInfoRes, error) {
	list, err := s.GetMenuList()
	if err != nil {
		return nil, err
	}
	var gList = make([]*model.SysAuthRuleInfoRes, 0, len(list))
	for _, v := range list {
		if v.MenuType == 2 && v.Status == 1 {
			gList = append(gList, v)
		}
	}
	return gList, nil
}

// GetIsMenuList 获取菜单列表
// @Summary 获取MenuType==0,1菜单列表
// @X-module  {"name": "system"}
// @Tags 菜单,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=[]model.SysAuthRuleInfoRes} "成功返回"
// @Router /system/auth/getMenus [get]
func (s *rule) GetIsMenuList() ([]*model.SysAuthRuleInfoRes, error) {
	list, err := s.GetMenuList()
	if err != nil {
		return nil, err
	}
	var gList = make([]*model.SysAuthRuleInfoRes, 0, len(list))
	for _, v := range list {
		if v.MenuType == 0 || v.MenuType == 1 {
			gList = append(gList, v)
		}
	}
	return gList, nil
}

// GetMenuIsStatusList 获取status==1的菜单列表
func (s *rule) GetMenuIsStatusList() ([]*model.SysAuthRuleInfoRes, error) {
	list, err := s.GetMenuList()
	if err != nil {
		return nil, err
	}
	var gList = make([]*model.SysAuthRuleInfoRes, 0, len(list))
	for _, v := range list {
		if v.Status == 1 {
			gList = append(gList, v)
		}
	}
	return gList, nil
}

//检查菜单规则是否存在
func (s *rule) CheckMenuNameUnique(name string, id int) bool {
	return dao.SysAuthRule.CheckMenuNameUnique(name, id)
}

//检查菜单路由地址是否已经存在
func (s *rule) CheckMenuPathUnique(path string, id int) bool {
	return dao.SysAuthRule.CheckMenuPathUnique(path, id)
}

// AddMenu 新增菜单
// @Summary 新增菜单
// @X-module  {"name": "system"}
// @Tags 菜单,20221102NEW
// @Accept json
// @Produce  json
// @Param menuType path integer true "菜单类型0 目录 1 菜单 2 按钮" example(1)
// @Param parentId path integer true "父节点id" example(0)
// @Param name path string true "规则"      example(aaa)
// @Param menuName path string true "名称" example(菜单)
// @Param icon path string false "图标"      example(qwert)
// @Param orderNum path integer false "排序" example(1)
// @Param component path string true "组件"      example(a)
// @Param is_frame path integer true "是否外链 0 否 1 是" example(0)
// @Param visible path integer true "是否显示 0 隐藏 1 显示" example(1)
// @Param `path` path string false "路由地址" example(“”)
// @Param jumpPath path string false "跳转路由" example(“”)
// @Param status path string true "菜单状态" example(“1”)
// @Param moduleType path integer true "所属模块" example(“sys_admin”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/addMenu [post]
func (s *rule) AddMenu(req *model.MenuReq) (insertId int64, err error) {
	result, e := dao.SysAuthRule.Insert(req)
	if e != nil {
		return 0, e
	}
	lastId, e := result.LastInsertId()
	if e != nil {
		return 0, e
	}
	return lastId, nil
}

//获取分类模型选项
func (s *rule) ModelOptions(module string) (models []*model.SysModelInfo, err error) {
	dictType := ""
	switch module {
	case "gov_work":
		//政务平台
		dictType = "gov_cate_models"
	}

	if dictType != "" {
		//栏目模型分类
		//var modelOptions g.Map
		modelOptions, e := SysDictData.GetDictWithDataByType(&model.GetDictReq{
			DictType: dictType,
		})
		if e != nil {
			err = e
			return
		}
		values := gconv.SliceAny(modelOptions.Values)
		keys := make([]int, len(values))
		for k, val := range values {
			data := gconv.Map(val)
			keys[k] = gconv.Int(data["key"])
		}
		//获取对应模型
		models, err = SysInfo.GetModelsByCateIds(keys)
		if err != nil {
			return
		}
	}
	return
}

func (s *rule) One(id uint64) (*model.SysAuthRule, error) {
	return dao.SysAuthRule.Where("id = ?", id).FindOne()
}

// EditMenu 编辑菜单
// @Summary 编辑菜单
// @X-module  {"name": "system"}
// @Tags 菜单,20221102NEW
// @Accept json
// @Produce  json
// @Param menuId path integer true "菜单id" example(1)
// @Param menuType path integer true "菜单类型0 目录 1 菜单 2 按钮" example(1)
// @Param parentId path integer true "父节点id" example(0)
// @Param name path string true "规则"      example(aaa)
// @Param menuName path string true "名称" example(菜单)
// @Param icon path string false "图标"      example(qwert)
// @Param orderNum path integer false "排序" example(1)
// @Param component path string true "组件"      example(a)
// @Param is_frame path integer true "是否外链 0 否 1 是" example(0)
// @Param visible path integer true "是否显示 0 隐藏 1 显示" example(1)
// @Param `path` path string false "路由地址" example(“”)
// @Param jumpPath path string false "跳转路由" example(“”)
// @Param status path string true "菜单状态" example(“1”)
// @Param moduleType path integer true "所属模块" example(“sys_admin”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/editMenu [put]
func (s *rule) EditMenu(req *model.MenuReq, id int) (rows int64, err error) {
	result, e := dao.SysAuthRule.Where("id = ?", id).Update(req)
	if e != nil {
		err = e
		return
	}
	r, e := result.RowsAffected()
	if e != nil {
		err = e
		return
	}
	return r, nil
}

// DeleteMenuByIds 删除菜单
// @Summary 删除菜单
// @X-module  {"name": "system"}
// @Tags 菜单,20221102NEW
// @Accept json
// @Produce  json
// @Param ids path array true "菜单id数组" example([1])
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/auth/deleteMenu [delete]
func (s *rule) DeleteMenuByIds(ids []int) (err error) {
	var list []*model.SysAuthRuleInfoRes
	list, err = s.GetMenuList()
	if err != nil {
		return
	}
	childrenIds := make([]int, 0, len(list))
	for _, id := range ids {
		rules := s.FindSonByParentId(list, gconv.Uint(id))
		for _, child := range rules {
			childrenIds = append(childrenIds, gconv.Int(child.Id))
		}
	}
	ids = append(ids, childrenIds...)
	_, err = dao.SysAuthRule.Where("id in (?)", ids).Unscoped().Delete() // 硬删除
	return
}

func (s *rule) ParentSonSort(list []*model.SysAuthRuleInfoRes, pid uint) []*model.SysAuthRuleInfoRes {
	newList := make([]*model.SysAuthRuleInfoRes, 0, len(list))
	for _, v := range list {
		if pid == v.Pid {
			newList = append(newList, v)
			newList2 := s.ParentSonSort(list, v.Id)
			newList = append(newList, newList2...)
		}
	}
	return newList
}

func (s *rule) FindSonByParentId(list []*model.SysAuthRuleInfoRes, pid uint) []*model.SysAuthRuleInfoRes {
	children := make([]*model.SysAuthRuleInfoRes, 0, len(list))
	for _, v := range list {
		if v.Pid == pid {
			children = append(children, v)
			fChildren := s.FindSonByParentId(list, v.Id)
			children = append(children, fChildren...)
		}
	}
	return children
}
