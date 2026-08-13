package service

import (
	"context"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"
	comModel "messier/app/model/request"
	comService "messier/app/util/zcache"

	"github.com/gogf/gf/os/gtime"

	"github.com/gogf/gf/container/garray"
	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/util/gconv"
)

type sysDictType struct {
}

var SysDictType = new(sysDictType)

// SelectList 获取字典列表
// @Summary 获取字典列表
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictName query string false "名称"      example(demo)
// @Param dictType query string false "类型" example(1)
// @Param status query string false "状态 0 停用 1 正常"      example(1)
// @Param beginTime query string false "开始时间" example(2022-10-01)
// @Param endTime query string false "结束时间" example(2022-11-01)
// @Param pageNum query integer false "页数" example(1)
// @Param pageNum query integer false "每页数量" example(10)
// @Success 0 {object} 	response.Response{data=define.DictList} "成功返回"
// @Router /system/config/dict/type/list [get]
func (s *sysDictType) SelectList(req *model.ListSysDictTypeReq) (ret *define.DictList, err error) {
	d := dao.SysDictType.Ctx(req.Ctx)
	if req.DictName != "" {
		d = d.Where(dao.SysDictType.Columns.DictName+" like ?", "%"+req.DictName+"%")
	}
	if req.DictType != "" {
		d = d.Where(dao.SysDictType.Columns.DictType+" like ?", "%"+req.DictType+"%")
	}
	if req.Status != "" {
		d = d.Where(dao.SysDictType.Columns.Status+" = ", gconv.Int(req.Status))
	}
	if req.BeginTime != "" {
		d = d.Where(dao.SysDictType.Columns.CreatedAt+" >=?", req.BeginTime)
	}
	if req.EndTime != "" {
		d = d.Where(dao.SysDictType.Columns.CreatedAt+" <=?", gtime.New(req.EndTime).EndOfDay())
	}
	total, err := d.Count()
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取总行数失败")
		return
	}
	if req.PageNum == 0 {
		req.PageNum = 1
	}
	page := req.PageNum
	if req.PageSize == 0 {
		req.PageSize = comModel.PageSize
	}
	var list = []*model.SysDictTypeInfoRes{}
	err = d.Fields(model.SysDictTypeInfoRes{}).Page(page, req.PageSize).
		Order(dao.SysDictType.Columns.DictId + " asc").Scan(&list)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取数据失败")
	}
	ret = &define.DictList{
		Total: total,
		Page:  page,
		List:  list,
	}
	return ret, nil
}

// ExistsDictType 检查类型是否已经存在
func (s *sysDictType) ExistsDictType(dictType string, dictId ...int64) bool {
	d := dao.SysDictType.Fields(dao.SysDictType.Columns.DictId).
		Where(dao.SysDictType.Columns.DictType, dictType)
	if len(dictId) > 0 {
		d = d.And(dao.SysDictType.Columns.DictId+" !=? ", dictId)
	}
	dict, err := d.FindOne()
	if err != nil {
		g.Log().Error(err)
		return false
	}
	if dict != nil {
		return true
	}
	return false
}

// Add 新增字典
// @Summary 新增字典
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictName formData string true "字典名称"      example(demo999)
// @Param dictType formData string true "字典类型" example(1)
// @Param status formData string true "状态0 停用 1 正常"      example(1)
// @Param remark formData string false "备注" example(“”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/config/dict/type/add [post]
func (s *sysDictType) Add(req *model.SysDictTypeAddReq) error {
	_, err := dao.SysDictType.Insert(req)
	if err != nil {
		g.Log().Debug(err)
		err = gerror.New("保存到数据库失败")
	}
	return err
}

// Edit 编辑字典
// @Summary 编辑字典
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictId formData string true "字典id"      example(3)
// @Param dictName formData string true "字典名称"      example(demo999)
// @Param dictType formData string true "字典类型" example(1)
// @Param status formData string true "状态0 停用 1 正常"      example(1)
// @Param remark formData string false "备注" example(“”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/config/dict/type/edit [put]
func (s *sysDictType) Edit(ctx context.Context, req *model.SysDictTypeEditReq) error {
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
		dt, err := dao.SysDictType.Fields(dao.SysDictType.Columns.DictType).FindOne(req.DictId)
		if err != nil {
			return err
		}
		//修改字典类型
		_, err = dao.SysDictType.TX(tx).FieldsEx(dao.SysDictType.Columns.CreateBy,
			dao.SysDictType.Columns.DictId).Where("dict_id = ?", req.DictId).Update(req)
		if err != nil {
			return err
		}
		//修改字段数据的类型
		_, err = dao.SysDictData.TX(tx).Data(g.Map{dao.SysDictData.Columns.DictType: req.DictType}).
			Where(dao.SysDictData.Columns.DictType, dt.DictType).Update()
		return err
	})
	if err != nil {
		g.Log().Debug(err)
		err = gerror.New("保存到数据库失败")
	}
	return err
}

// Delete 删除字典
// @Summary 删除字典
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictIds formData array true "字典id数组"      example([3])
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/config/dict/type/delete [delete]
func (s *sysDictType) Delete(ctx context.Context, dictIds []int) (err error) {
	discs := ([]*model.SysDictType)(nil)
	discs, err = dao.SysDictType.Fields(dao.SysDictType.Columns.DictType).
		Where(dao.SysDictType.Columns.DictId+" in (?) ", dictIds).All()
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("没有要删除的数据")
		return
	}
	types := garray.NewStrArray()
	for _, dt := range discs {
		types.Append(dt.DictType)
	}
	if types.Len() > 0 {
		err = g.DB().Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
			_, err = dao.SysDictType.TX(tx).Delete(dao.SysDictType.Columns.DictId+" in (?) ", dictIds)
			if err != nil {
				g.Log().Error(err)
				err = gerror.New("删除类型失败")
				return err
			}
			_, err = dao.SysDictData.TX(tx).Delete(dao.SysDictData.Columns.DictType+" in (?) ", types.Slice())
			if err != nil {
				g.Log().Error(err)
				err = gerror.New("删除字典数据失败")
				return err
			}
			return nil
		})
	}
	return
}

// GetDictById 获取字典类型
// @Summary 获取字典类型dict
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param id query integer true "字典类型id"      example(3)
// @Success 0 {object} 	response.Response{data=model.SysDictType} "成功返回"
// @Router /system/config/dict/type/one [get]
func (s *sysDictType) GetDictById(id int) (dict *model.SysDictType, err error) {
	dict, err = dao.SysDictType.FindOne(dao.SysDictType.Columns.DictId, id)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取字典类型失败")
		return
	}
	if dict == nil {
		err = gerror.New("不存在的字典类型")
	}
	return
}

// GetAllDictType 获取所有正常状态下的字典类型
// @Summary 获取字典类型列表
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=[]model.SysDictType} "成功返回"
// @Router /system/config/dict/type/one [get]
func (s *sysDictType) GetAllDictType() (list []*model.SysDictType, err error) {
	cache := comService.Cache.New()
	//从缓存获取
	data := cache.Get(comService.SysDict + "_dict_type_all")
	if data != nil {
		err = gconv.Structs(data, &list)
		return
	}
	err = dao.SysDictType.Where("status", 1).Order("dict_id ASC").Scan(&list)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取字典类型数据出错")
		return
	}
	//缓存
	cache.Set(comService.SysDict+"_dict_type_all", list, 0, comService.SysDictTag)
	return
}
