package service

import (
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"
	comModel "messier/app/model/request"
	"messier/app/util/tools"

	"github.com/gogf/gf/encoding/gjson"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/grpool"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
)

type sysOperLog struct {
	Pool *grpool.Pool
}

var SysOperLog = &sysOperLog{
	Pool: grpool.New(100),
}

func (s *sysOperLog) Invoke(data *dao.SysOperLogAdd) {
	s.Pool.Add(func() {
		//写入日志数据
		s.OperationLogAdd(data)
	})
}

// OperationLogAdd 添加操作日志
func (s sysOperLog) OperationLogAdd(data *dao.SysOperLogAdd) {
	insertData := g.Map{
		dao.SysOperLog.C.Method:        data.Url.Path,
		dao.SysOperLog.C.RequestMethod: data.Method,
		dao.SysOperLog.C.OperatorType:  data.OperatorType,
		dao.SysOperLog.C.OperName:      data.User.UserName,
		dao.SysOperLog.C.OperIp:        data.ClientIp,
		dao.SysOperLog.C.OperLocation:  tools.GetCityByIp(data.ClientIp),
		dao.SysOperLog.C.OperTime:      gtime.Now(),
	}
	rawQuery := data.Url.RawQuery
	if rawQuery != "" {
		rawQuery = "?" + rawQuery
	}
	insertData[dao.SysOperLog.C.OperUrl] = data.Url.Path + rawQuery
	if data.Params != nil {
		if v, ok := data.Params["apiReturnRes"]; ok {
			res := gconv.Map(v)
			if gconv.Int(res["code"]) == 0 {
				insertData[dao.SysOperLog.C.Status] = 1
			} else {
				insertData[dao.SysOperLog.C.Status] = 0
			}
			if _, ok = res["data"]; ok {
				delete(res, "data")
			}
			b, _ := gjson.Encode(res)
			if len(b) > 0 {
				insertData[dao.SysOperLog.C.JsonResult] = string(b)
			}
			delete(data.Params, "apiReturnRes")
		}
		b, _ := gjson.Encode(data.Params)
		if len(b) > 0 {
			insertData[dao.SysOperLog.C.OperParam] = string(b)
		}
	}
	_, err := dao.SysOperLog.Insert(insertData)
	if err != nil {
		g.Log().Error(err)
	}
}

// OperationLogListByPage 获取操作日志
// @Summary 获取操作日志
// @X-module  {"name": "system"}
// @Tags 操作日志,20221102NEW
// @Accept json
// @Produce  json
// @Param operName query string false "操作人"      example(“”)
// @Param requestMethod query string false "请求方式"      example(“get”)
// @Param status query integer false "状态 0 失败1 成功"      example(1)
// @Param beginTime query string false "开始时间" example(2022-10-01)
// @Param endTime query string false "结束时间" example(2022-11-01)
// @Param pageNum query integer false "页数" example(1)
// @Param pageNum query integer false "每页数量" example(10)
// @Success 0 {object} 	response.Response{data=define.OperaLogList} "成功返回"
// @Router /system/monitor/operaLog/list [get]
func (s *sysOperLog) OperationLogListByPage(req *dao.SysOperLogSearchReq) (ret define.OperaLogList, err error) {
	operaLogModel := dao.SysOperLog.M
	order := "oper_id DESC"
	if req != nil {
		if req.OperName != "" {
			operaLogModel = operaLogModel.Where("oper_name like ?", "%"+req.OperName+"%")
		}
		if req.RequestMethod != "" {
			operaLogModel = operaLogModel.Where("request_method = ?", req.RequestMethod)
		}
		if req.Status != "" {
			operaLogModel = operaLogModel.Where("status", gconv.Int(req.Status))
		}
		if req.BeginTime != "" {
			operaLogModel = operaLogModel.Where("oper_time >=", gtime.New(req.BeginTime).StartOfDay())
		}
		if req.EndTime != "" {
			operaLogModel = operaLogModel.Where("oper_time <=", gtime.New(req.EndTime).EndOfDay())
		}
		if req.SortName != "" {
			if req.SortOrder != "" {
				order = req.SortName + " " + req.SortOrder
			} else {
				order = req.SortName + " DESC"
			}
		}
	}
	total, err := operaLogModel.Count()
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
	var Operalist []*model.SysOperLog
	err = operaLogModel.Page(page, req.PageSize).Order(order).Scan(&Operalist)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取数据失败")
	}
	ret = define.OperaLogList{
		Page:         page,
		Total:        total,
		OperaLogList: Operalist,
	}
	return
}

// DeleteOperationLogByIds 删除操作日志
// @Summary 删除操作日志
// @X-module  {"name": "system"}
// @Tags 操作日志,20221102NEW
// @Accept json
// @Produce  json
// @Param ids formData array true "id数组"      example()
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/operaLog/delete [delete]
func (s *sysOperLog) DeleteOperationLogByIds(ids []int) (err error) {
	if len(ids) == 0 {
		err = gerror.New("参数错误")
		return
	}
	_, err = dao.SysOperLog.Delete("oper_id in (?)", ids)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("删除失败")
	}
	return
}

// GetOperationLogById 获取操作日志信息详情
// @Summary 获取操作日志信息详情
// @X-module  {"name": "system"}
// @Tags 操作日志,20221102NEW
// @Accept json
// @Produce  json
// @Param id query integer true "id"      example(1)
// @Success 0 {object} 	response.Response{data=model.SysOperLog} "成功返回"
// @Router /system/monitor/operaLog/detail [get]
func (s *sysOperLog) GetOperationLogById(id int64) (log *model.SysOperLog, err error) {
	if id == 0 {
		err = gerror.New("参数错误")
		return
	}
	err = dao.SysOperLog.Where("oper_id", id).Scan(&log)
	if err != nil {
		g.Log().Error(err)
	}
	if err != nil || log == nil {
		err = gerror.New("获取操作日志失败")
	}
	return
}

// ClearOperationLog 清空操作日志
// @Summary 清空操作日志
// @X-module  {"name": "system"}
// @Tags 操作日志,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/operaLog/clear [delete]
func (s *sysOperLog) ClearOperationLog() (err error) {
	_, err = g.DB().Exec("delete from " + dao.SysOperLog.Table)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("清除失败")
		return err
	}
	return
}
