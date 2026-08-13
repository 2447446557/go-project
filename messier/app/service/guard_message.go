package service

import (
	"fmt"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"
	comModel "messier/app/model/request"

	"github.com/gogf/gf/errors/gerror"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
)

// GetMessage 获取网关日志
// @Summary 获取网关日志
// @X-module  {"name": "system"}
// @Tags 网关日志,20221102NEW
// @Accept json
// @Produce  json
// @Param commName query string false "通讯名称"
// @Param commType query string false "通讯类型"
// @Param collName query string false "采集串口名称"
// @Param nodeName query string false "采集站号"
// @Param beginTime query string false "开始时间"
// @Param endTime query string false "结束时间"
// @Param pageNum query integer false "页数" example(1)
// @Param pageNum query integer false "每页数量" example(10)
// @Success 0 {object} 	response.Response{data=define.MessageFormat} "成功返回"
// @Router /system/monitor/gateway/list [get]
func GetMessage(data *define.GetMessage) (*define.MessageFormat, error) {
	messageDao := dao.GuardMessageFailLog.Fields("*")
	if len(data.CommName) > 0 {
		messageDao = messageDao.Where(fmt.Sprintf("%v like '%%%v%%'",
			dao.GuardMessageFailLog.C.CommName, data.CommName))
	}
	if len(data.CommType) > 0 {
		messageDao = messageDao.Where(g.Map{dao.GuardMessageFailLog.C.CommType: data.CommType})
	}
	if len(data.CollName) > 0 {
		messageDao = messageDao.Where(fmt.Sprintf("%v like '%%%v%%'",
			dao.GuardMessageFailLog.C.CollName, data.CollName))
	}
	if len(data.NodeName) > 0 {
		messageDao = messageDao.Where(fmt.Sprintf("%v like '%%%v%%'",
			dao.GuardMessageFailLog.C.NodeName, data.NodeName))
	}

	if len(data.BeginTime) > 0 {
		messageDao = messageDao.Where("created_at >= ?", gtime.New(data.BeginTime).Unix())
	}
	if len(data.EndTime) > 0 {
		messageDao = messageDao.Where("created_at <= ?", gtime.New(data.EndTime).Unix())
	}

	count, err := messageDao.FindCount()
	if err != nil {
		glog.Errorf("acquire info from guard message failed,err:%v", err)
		return nil, fmt.Errorf("获取总行数失败")
	}
	if data.PageNum == 0 {
		data.PageNum = 1
	}
	page := data.PageNum
	if data.PageSize == 0 {
		data.PageSize = comModel.PageSize
	}

	var message []*model.GuardMessageFailLog
	if len(data.OrderBy) > 0 {
		messageDao = messageDao.Order(data.OrderBy)
	}
	messageDao = messageDao.Order("created_at desc")
	err = messageDao.Page(page, data.PageSize).Scan(&message)
	if err != nil {
		glog.Errorf("acquire info from guard message failed,err:%v", err)
		return nil, fmt.Errorf("数据库查询失败")
	}
	return &define.MessageFormat{
		Total: count,
		Page:  page,
		List:  message,
	}, nil
}

// MessageAdd 新增网关日志
// @Summary 新增网关日志
// @X-module  {"name": "system"}
// @Tags 网关日志,20221102NEW
// @Accept json
// @Produce  json
// @Param data body model.GuardMessageFailLog true "参数"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/gateway/add [post]
func MessageAdd(data *model.GuardMessageFailLog) error {
	return dao.GuardMessageFailLog.Create(data)
}

// ClearMessage 清空网关日志
// @Summary 清空网关日志
// @X-module  {"name": "system"}
// @Tags 网关日志,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/gateway/clear [delete]
func ClearMessage() (err error) {
	_, err = g.DB().Exec("delete from " + dao.GuardMessageFailLog.Table)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("清除失败")
		return err
	}
	g.DB().Exec("vacuum")
	return
}
