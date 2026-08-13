package service

import (
	"encoding/json"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
)

type sysNotify struct {
}

var SysNotify = new(sysNotify)

// AddNotifySetting 新增通知设置
// @Summary 新增通知设置
// @X-module  {"name": "system"}
// @Tags 通知设置,20221102NEW
// @Accept json
// @Produce  json
// @Param data body define.AddNoticeSetting true "参数"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/notify/add [post]
func (s *sysNotify) AddNotifySetting(data *define.AddNoticeSetting) (err error) {
	param, err := json.Marshal(data.Param)
	if err != nil {
		return err
	}
	req := define.AddNoticeSetting{
		Name:   data.Name,
		Type:   data.Type,
		Status: 1,
		Param:  param,
	}
	_, err = dao.SysNotify.Insert(req)
	if err != nil {
		return err
	}
	return
}

// EditNotifySetting 编辑通知设置
// @Summary 编辑通知设置
// @X-module  {"name": "system"}
// @Tags 通知设置,20221102NEW
// @Accept json
// @Produce  json
// @Param data body define.EditNoticeSetting true "参数"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/notify/edit [put]
func (s *sysNotify) EditNotifySetting(data *define.EditNoticeSetting) (err error) {
	var notify = &model.SysNotify{}
	err = dao.SysNotify.Where("id = ?", data.Id).Scan(&notify)
	if err != nil {
		g.Log().Error(err)
	}
	param, err := json.Marshal(data.Param)
	if err != nil {
		return err
	}
	req := define.AddNoticeSetting{
		Name:   data.Name,
		Type:   data.Type,
		Status: notify.Status,
		Param:  param,
	}
	_, err = dao.SysNotify.Where("id = ?", data.Id).Update(req)
	if err != nil {
		return err
	}
	return
}

// NotifyList 获取通知设置列表
// @Summary 获取通知设置列表
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param name query string false "任务名" example(test1)
// @Param type query int false "类型"      example(1)
// @Param status query int false "状态 0全部 1启用 2停用"      example(1)
// @Success 0 {object} 	response.Response{data=define.NotifyList} "成功返回"
// @Router /system/monitor/notify/list [get]
func (s *sysNotify) NotifyList(req *define.SysNotifySearchReq) (ret define.NotifyList, err error) {
	NotifyModel := dao.SysNotify.M
	if req != nil {
		if req.Type > 0 {
			NotifyModel = NotifyModel.Where("type", req.Type)
		}
		if req.Status > 0 {
			NotifyModel = NotifyModel.Where("status", req.Status)
		}
		if req.NotifyName != "" {
			NotifyModel = NotifyModel.Where("name like ?", "%"+req.NotifyName+"%")
		}
	}
	total, err := NotifyModel.Count()
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取总行数失败")
		return
	}
	list := []*model.SysNotify{}
	err = NotifyModel.Order("id asc").Scan(&list)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取数据失败")
	}
	res := []*define.SysNotify{}
	mapT := map[string]string{}
	typeList := []*model.SysDictData{}
	err = dao.SysDictData.Where("dict_type = ", "sys_notify_type").Scan(&typeList)
	for _, v := range typeList {
		mapT[v.DictValue] = v.DictLabel
	}
	for _, v := range list {
		var param = make(map[string]interface{})
		if v.Param != nil {
			//维修信息，json字符串转结构体gconv.Bytes(notify.Param)
			err = json.Unmarshal(v.Param, &param)
			if err != nil {
				g.Log().Error(err)
			}
		}
		typeName := ""
		if _, ok := mapT[gconv.String(v.Type)]; ok {
			typeName = mapT[gconv.String(v.Type)]
		}
		res = append(res, &define.SysNotify{
			Id:       v.Id,
			Type:     v.Type,
			TypeName: typeName,
			Param:    param,
			Name:     v.Name,
			Status:   v.Status,
		})
	}
	ret = define.NotifyList{
		Total: total,
		List:  res,
	}
	return
}

// GetNotifyById 获取通知设置详情
// @Summary 获取通知设置详情
// @X-module  {"name": "system"}
// @Tags 用户,20221102NEW
// @Accept json
// @Produce  json
// @Param id query integer true "id" example(10)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/notify/get [get]
func (s *sysNotify) GetNotifyById(id int64) (ret *define.SysNotify, err error) {
	if id == 0 {
		err = gerror.New("参数错误")
		return
	}
	var notify = &model.SysNotify{}
	err = dao.SysNotify.Where("id", id).Scan(&notify)
	if err != nil {
		g.Log().Error(err)
	}
	var param = make(map[string]interface{})
	if notify.Param != nil {
		//维修信息，json字符串转结构体gconv.Bytes(notify.Param)
		err = json.Unmarshal(notify.Param, &param)
		if err != nil {
			g.Log().Error(err)
		}
	}
	ret = &define.SysNotify{
		Id:     notify.Id,
		Type:   notify.Type,
		Param:  param,
		Name:   notify.Name,
		Status: notify.Status,
	}
	if ret == nil || err != nil {
		err = gerror.New("获取任务信息失败")
	}
	return ret, nil
}

// DeleteNotifyByIds 删除通知设置
// @Summary 删除通知设置
// @X-module  {"name": "system"}
// @Tags 定时任务,20221102NEW
// @Accept json
// @Produce  json
// @Param ids formData array true "id数组"      example()
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/notify/delete [delete]
func (s *sysNotify) DeleteNotifyByIds(ids []int) (err error) {
	if len(ids) == 0 {
		err = gerror.New("参数错误")
		return
	}

	_, err = dao.SysNotify.Delete(dao.SysNotify.C.Id+" in (?)", ids)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("删除失败")
	}
	return
}

// SetNotifySettingStatus 启停通知设置
// @Summary 启停通知设置
// @X-module  {"name": "system"}
// @Tags 通知设置,20221102NEW
// @Accept json
// @Produce  json
// @Param id formData integer true "通知设置ID"
// @Param status formData integer true "1 启用 2 停用；"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/notify/status [put]
func (s *sysNotify) SetNotifySettingStatus(data *define.SetNotifyStatus) (err error) {
	var notify model.SysNotify
	err = dao.SysNotify.Where("id = ?", data.Id).Scan(&notify)
	if err != nil {
		return err
	}
	if notify.Status == data.Status {
		return nil
	}
	_, err = dao.SysNotify.Where("id = ?", data.Id).Update(g.Map{dao.SysNotify.C.Status: data.Status})
	if err != nil {
		return err
	}
	return nil
}
