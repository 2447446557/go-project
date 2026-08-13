package service

import (
	"database/sql"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"
	comModel "messier/app/model/request"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/util/gconv"
)

type sysDictData struct{}

var SysDictData = new(sysDictData)

// DictDataList 根据字典类型获取字典数据列表
// @Summary 根据字典类型获取字典数据列表
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictLabel query string false "名称"      example(demo)
// @Param dictType query string false "类型" example(sys_log_sign)
// @Param status query string false "状态 0 停用 1 正常"      example(1)
// @Param beginTime query string false "开始时间" example(2022-10-01)
// @Param endTime query string false "结束时间" example(2022-11-01)
// @Param pageNum query integer false "页数" example(1)
// @Param pageNum query integer false "每页数量" example(10)
// @Success 0 {object} 	response.Response{data=define.DictList} "成功返回"
// @Router /system/config/dict/data/list [get]
func (s sysDictData) DictDataList(req *model.SelectDictPageReq) (ret *define.DictDataList, err error) {
	d := dao.SysDictData.Ctx(req.Ctx)
	total := 0
	if req != nil {
		if req.DictLabel != "" {
			d = d.Where(dao.SysDictData.Columns.DictLabel+" like ?", "%"+req.DictLabel+"%")
		}
		if req.Status != "" {
			d = d.Where(dao.SysDictData.Columns.Status+" = ", gconv.Int(req.Status))
		}
		if req.DictType != "" {
			d = d.Where(dao.SysDictData.Columns.DictType+" = ?", req.DictType)
		}
		total, err = d.Count()
		if err != nil {
			g.Log().Error(err)
			err = gerror.New("获取总行数失败")
			return
		}
		if req.PageNum == 0 {
			req.PageNum = 1
		}
	}
	page := req.PageNum
	if req.PageSize == 0 {
		req.PageSize = comModel.PageSize
	}
	list, err := d.Page(page, req.PageSize).Order(dao.SysDictData.Columns.DictSort + " asc," +
		dao.SysDictData.Columns.DictCode + " asc").All()
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取数据失败")
		return
	}
	ret = &define.DictDataList{
		Total: total,
		Page:  page,
		List:  list,
	}
	return ret, nil
}

// GetDictWithDataByType 通过字典键类型获取选项
// @Summary 通过字典键类型获取选项
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictType query string true "字典类型"      example()
// @Param defaultValue query string false "默认值"      example(123)
// @Success 0 {object} 	response.Response{data=model.DictRes} "成功返回"
// @Router /system/config/dict/data/getDictData [get]
func (s sysDictData) GetDictWithDataByType(req *model.GetDictReq) (dict *model.DictRes,
	err error) {
	dict = &model.DictRes{}
	//获取类型数据
	err = dao.SysDictType.Ctx(req.Ctx).Where(dao.SysDictType.Columns.DictType, req.DictType).
		And(dao.SysDictType.Columns.Status, 1).Fields(model.DictTypeRes{}).Scan(&dict.Info)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取字典类型失败")
	}
	err = dao.SysDictData.Ctx(req.Ctx).Fields(model.DictDataRes{}).
		Where(dao.SysDictData.Columns.DictType, req.DictType).
		Order(dao.SysDictData.Columns.DictSort + " asc," +
			dao.SysDictData.Columns.DictCode + " asc").
		Scan(&dict.Values)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取字典数据失败")
	}

	//设置给定的默认值
	for _, v := range dict.Values {
		if req.DefaultValue != "" {
			if gstr.Equal(req.DefaultValue, v.DictValue) {
				v.IsDefault = 1
			} else {
				v.IsDefault = 0
			}
		}
	}
	return
}

// CheckDictTypeUniqueAll 检查字典类型是否唯一
func (s *sysDictData) CheckDictTypeUniqueAll(dictType string) bool {
	dict, err := dao.SysDictData.FindOne(dao.SysDictData.Columns.DictType+"=?", dictType)
	if err != nil {
		g.Log().Error(err)
		return false
	}
	if dict != nil {
		return false
	}
	return true
}

// AddSave 新增字典数据
// @Summary 新增字典数据
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictLabel formData string true "数据名称"      example(demo999)
// @Param dictValue formData string true "数据值" example(123)
// @Param dictType formData string true "字典类型名称"      example(sys_log_sign)
// @Param dictSort formData integer true "排序权重" example(1)
// @Param isDefault formData string true "是否默认0 否 1 是"      example(1)
// @Param status formData string true "状态0 停用 1 正常"      example(1)
// @Param remark formData string false "备注" example(“”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/config/dict/data/add [post]
func (s *sysDictData) AddSave(req *model.DictDataAddReq) (id int64, err error) {
	var res sql.Result
	res, err = dao.SysDictData.Data(req).Insert()
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("添加字典数据失败")
		return
	}
	id, err = res.LastInsertId()
	return
}

// GetDictDataById 通过字典数据id获取字典数据
// @Summary 通过字典数据id获取字典数据
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictCode query string true "字典数据id"      example(66)
// @Success 0 {object} 	response.Response{data=model.SysDictData} "成功返回"
// @Router /system/config/dict/data/one [get]
func (s sysDictData) GetDictDataById(id int) (data *model.SysDictData, err error) {
	return dao.SysDictData.GetById(uint64(id))

}

// EditSaveData 修改字典数据
// @Summary 修改字典数据
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param dictLabel formData string true "数据名称"      example(demo999)
// @Param dictValue formData string true "数据值" example(123)
// @Param dictType formData string true "字典类型名称"      example(sys_log_sign)
// @Param dictSort formData integer true "排序权重" example(1)
// @Param isDefault formData string true "是否默认0 否 1 是"      example(1)
// @Param status formData string true "状态0 停用 1 正常"      example(1)
// @Param remark formData string false "备注" example(“”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/config/dict/data/edit [put]
func (s sysDictData) EditSaveData(req *model.EditDictDataReq) (err error) {
	err = dao.SysDictData.Edit(req)
	if err != nil {
		return err
	}
	return nil
}

// DeleteDictDataByIds 删除字典数据
// @Summary 删除字典数据
// @X-module  {"name": "system"}
// @Tags 字典,20221102NEW
// @Accept json
// @Produce  json
// @Param ids formData array true "字典数据id数组"      example([3])
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/config/dict/data/delete [delete]
func (s sysDictData) DeleteDictDataByIds(ids []int) error {
	_, err := dao.SysDictData.Where(dao.SysDictData.Columns.DictCode+" in(?)", ids).Delete()
	if err != nil {
		g.Log().Error(err)
		return gerror.New("删除失败")
	}
	return nil
}
