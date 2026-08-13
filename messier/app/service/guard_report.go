package service

import (
	"encoding/json"
	"fmt"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"
	"messier/app/model/response"
	"messier/app/util/common"
	"messier/app/util/report"
	"messier/app/util/report/mqttV5"
	"sort"

	"github.com/gogf/gf/errors/gerror"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
)

// GetReportList
// @Summary 获取上报节点列表
// @Description 获取上报节点列表
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param status query int false "状态 0全部 1启用 2停用"      example(1)
// @Success 200 {object} response.Response{data=[]model.ReportList}  "成功返回"
// @Router /api/v1/guard/device/report [GET]
func GetReportList(data *define.Status) ([]*model.ReportList, error) {
	var ret []*model.Report
	ReportModel := dao.Report.M
	if data.Status > 0 {
		ReportModel = ReportModel.Where("status", data.Status)
	}
	err := ReportModel.Scan(&ret)
	if err != nil {
		glog.Errorf("acquire info from report failed,err:%v", err)
		return nil, gerror.New("数据库错误")
	}
	reportList := make([]*model.ReportList, 0, len(ret))
	for _, r := range ret {
		switch r.Protocol {
		case common.ProtocolMqttV5:
			dP := mqttV5.Param{}
			_ = json.Unmarshal(r.Param, &dP)
			c := model.ReportList{}
			c.Ip = r.Ip
			c.Port = r.Port
			c.Param = dP
			c.ServiceName = r.ServiceName
			c.Protocol = r.Protocol
			c.Status = r.Status
			c.Id = r.Id
			c.Interval = r.Interval
			c.Status = r.Status
			c.UserName = r.UserName
			c.Password = r.Password
			reportList = append(reportList, &c)
		}
	}
	return reportList, nil
}

// GetReportType
// @Summary 获取上报类型
// @Description 获取上报类型
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Success 200 {object} response.Response{data=response.KVSort}  "成功返回"
// @Router /api/v1/guard/device/report/type [GET]
func GetReportType() response.KVSort {
	ret := response.KVSort{}
	for s, i := range report.ProtocolMap {
		ret = append(ret, response.KVInterface{
			Key:   s,
			Value: i,
		})
	}
	sort.Sort(ret)
	return ret
}

// AddIotReport
// @Summary 上报节点的增加
// @Description 不同的协议类型，不同的参数
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param data body model.ReportBase true "上报节点模板"
// @Success 200 {object} response.Response{data=response.KVSort}  "成功返回"
// @Router /api/v1/guard/device/report [POST]
func AddIotReport(data *model.ReportBase) error {
	// 1 校验存在重复
	exist, err := dao.Report.CheckNameExist(data.ServiceName)
	if err != nil {
		return err
	}
	if exist {
		return gerror.New("上报节点名称已经存在")
	}

	exist, err = dao.Report.CheckIpAndPortExist(data.Ip, data.Port)
	if err != nil {
		return err
	}
	if exist {
		return gerror.New("上报节点的IP和Port已经存在")
	}

	// 2 插入
	tx, err := g.DB().Begin()
	if err != nil {
		glog.Errorf("数据库事务创建失败,err:%v", err)
		return gerror.New("数据库连接失败")
	}
	lastId, err := dao.Report.Create(data, tx)
	if err != nil {
		tx.Rollback()
		return err
	}
	data.Id = uint(lastId)
	switch data.Protocol {
	case report.ProtocolMqtt5:
		err = addReportMqtt5(data)
	default:
		return gerror.New(fmt.Sprintf("暂不支持 %v 协议", data.Protocol))
	}
	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}

func addReportMqtt5(data *model.ReportBase) error {
	port := gconv.Int(data.Port)
	if port < 1 || port > 65535 {
		return gerror.New("端口号需要在1到65535之间")
	}
	p := mqttV5.ReportServiceGW{
		Id:          data.Id,
		ServiceName: data.ServiceName,
		IP:          data.Ip,
		Port:        data.Port,
		Status:      data.Status,
		Protocol:    data.Protocol,
		Interval:    data.Interval,
		UserName:    data.UserName,
		Password:    data.Password,
	}
	dP := mqttV5.Param{}
	err := gconv.Scan(data.Param, &dP)
	if err != nil {
		glog.Errorf("数据格式化错误,data:%v,pointer:%v,err:%v", data, p, err)
		return gerror.New("数据格式化错误，请校验参数")
	}
	p.Param = dP
	return mqttV5.Append(&p)
}

// DeleteIotReport
// @Summary 上报节点的删除
// @Description 上报节点的删除
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param data body define.ID true "上报节点ID"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/report [DELETE]
func DeleteIotReport(data *define.ID) error {
	ret, err := dao.Report.Get(g.Map{dao.Report.C.Id: data.Id})
	if err != nil {
		return err
	}
	if ret == nil {
		return gerror.New("上报服务不存在")
	}

	tx, err := g.DB().Begin()
	if err != nil {
		glog.Errorf("数据库事务创建失败,err:%v", err)
		return gerror.New("数据库连接失败")
	}
	switch ret.Protocol {
	case report.ProtocolMqtt5:
		err = mqttV5.Remove(data.Id)
	}

	if err != nil {
		tx.Rollback()
		return err
	}
	_, err = dao.Report.TX(tx).Delete(g.Map{dao.Report.C.Id: data.Id})
	if err != nil {
		tx.Rollback()
		glog.Errorf("delete report failed,id:%v,err:%v", data.Id, err)
		return gerror.New("数据库服务错误")
	}
	tx.Commit()
	return nil
}

// UpdateIotReport
// @Summary 上报节点的修改
// @Description 上报节点的修改，不允许修改协议类型
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param data body model.Report true "上报节点模板"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/report [PUT]
func UpdateIotReport(data *model.ReportBase) error {
	r, err := dao.Report.Get(g.Map{dao.Report.C.Id: data.Id})
	if err != nil {
		return err
	}
	if r == nil {
		return gerror.New("上报节点不存在")
	}
	if r.Protocol != data.Protocol {
		return gerror.New("不允许切换协议")
	}
	tx, err := g.DB().Begin()
	if err != nil {
		glog.Errorf("数据库事务创建失败,err:%v", err)
		return gerror.New("数据库连接失败")
	}
	data.Status = r.Status
	switch data.Protocol {
	case report.ProtocolMqtt5:
		err = updateMqttV5Report(data)
	}
	if err != nil {
		tx.Rollback()
		return err
	}
	err = dao.Report.Modify(data, tx)
	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}

func updateMqttV5Report(data *model.ReportBase) error {
	port := gconv.Int(data.Port)
	if port < 1 || port > 65535 {
		return gerror.New("端口号需要在1到65535之间")
	}
	p := mqttV5.ReportServiceGW{
		Id:          data.Id,
		ServiceName: data.ServiceName,
		IP:          data.Ip,
		Port:        data.Port,
		Status:      data.Status,
		Protocol:    data.Protocol,
		Interval:    data.Interval,
		UserName:    data.UserName,
		Password:    data.Password,
	}
	dP := mqttV5.Param{}
	err := gconv.Scan(data.Param, &dP)
	if err != nil {
		glog.Errorf("数据格式化错误,data:%v,pointer:%v,err:%v", data, p, err)
		return gerror.New("数据格式化错误，请校验参数")
	}
	p.Param = dP
	return mqttV5.Modify(&p)
}

// UpdateReportStatus
// @Summary 上报节点修改状态
// @Description 上报节点修改状态
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param data body define.ReportStatus true "上报节点模板"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/report/status [PUT]
func UpdateReportStatus(data *define.ReportStatus) error {
	r, err := dao.Report.Get(g.Map{dao.Report.C.Id: data.Id})
	if err != nil {
		return err
	}
	if r == nil {
		return gerror.New("上报节点不存在")
	}
	if r.Status == data.Status {
		return nil
	}
	tx, err := g.DB().Begin()
	if err != nil {
		glog.Errorf("数据库事务创建失败,err:%v", err)
		return gerror.New("数据库连接失败")
	}
	_, err = dao.Report.TX(tx).Update(
		g.Map{dao.Report.C.Status: data.Status},
		g.Map{dao.Report.C.Id: data.Id},
	)
	if err != nil {
		glog.Errorf("update report status failed,err:%v", err)
		return gerror.New("数据库错误")
	}
	err = updateStatus(data.Id, r.Protocol, data.Status)
	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}

func updateStatus(id uint, protocol string, status int) error {
	switch protocol {
	case report.ProtocolMqtt5:
		return mqttV5.UpdateStatus(id, status)
	default:
		return gerror.New(fmt.Sprintf("暂不支持 %v 协议", protocol))
	}
}
