package service

import (
	"context"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model/request"
	"messier/app/util/common"
	"messier/app/util/report/mqttV5"
	"sort"

	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/frame/g"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/os/glog"
)

// GetDeviceNodeByReportId
// @Summary 获取采集接口及对应的ID
// @Description 获取采集接口及对应的ID
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param id path int true "采集接口ID"      example(1)
// @Success 200 {object} response.Response{data=define.GetReportListArray}  "成功返回"
// @Router /api/v1/guard/report/nodeList/{id} [GET]
func GetDeviceNodeByReportId(data *define.ReportId) (*define.GetReportListArray, error) {
	var node []*define.ReportNode
	err := dao.GuardCollectionNode.As("a").
		LeftJoin(dao.GuardCollection.Table, "b", "a.coll_id = b.id").
		LeftJoin(dao.ReportNode.Table, "c", "c.node_id = a.id").
		Fields(
			"a.id as nodeId",
			"a.name as nodeName",
			"b.id as collId",
			"b.collName as collName",
			"c.id as reportId").
		Scan(&node)

	if err != nil {
		glog.Errorf("acquire info from mysql failed,err:%v", err)
		return nil, gerror.New("数据库错误")
	}

	cache := map[uint]*define.GetReportList{}
	for _, record := range node {
		if _, ok := cache[record.CollId]; !ok {
			t := &define.GetReportList{
				Collection: record.Collection,
			}
			cache[record.CollId] = t
		}
		record.Node.IsBind = record.ReportId == data.Id
		cache[record.CollId].List = append(cache[record.CollId].List, &record.Node)
	}

	ret := make(define.GetReportListArray, 0, len(cache))
	for _, list := range cache {
		ret = append(ret, *list)
	}
	sort.Sort(ret)
	return &ret, nil
}

// ReportBindDeviceNode
// @Summary 上报节点绑定设备节点
// @Description 上报节点绑定设备节点
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param reportId body int true "上报接口ID"      example(1)
// @Param nodeList body []int true "节点列表"      example(1)
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/report/node/bind [put]
func ReportBindDeviceNode(data *define.ReportBindDeviceNodeRes) error {
	// 1 校验采集节点是否存在
	report, err := dao.Report.Get(g.Map{"id": data.ReportId})
	if err != nil {
		return err
	}
	if report == nil {
		return gerror.New("上报节点不存在")
	}
	// 2 校验设备节点是否都存在
	if len(data.NodeList) > 0 {
		exist, e := dao.GuardCollectionNode.CheckAllNodeIsExist(data.NodeList)
		if e != nil {
			return e
		}
		if !exist {
			return gerror.New("部分设备节点不存在")
		}
	}

	return g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		// 3 删除旧的绑定信息
		err = dao.ReportNode.Remove(data.ReportId, tx)
		if err != nil {
			return err
		}
		// 4 新增新的绑定信息
		err = dao.ReportNode.AppendSlice(data.ReportId, data.NodeList, tx)
		return updateReportNode(report.Protocol, data.ReportId, data.NodeList)
	})
}

// updateReportNode 更新上报节点
func updateReportNode(protocol string, reportId uint, nodeList []uint) error {
	switch protocol {
	case common.ProtocolMqttV5:
		var nodes []*mqttV5.ReportNode
		if len(nodeList) > 0 {
			nodeInfo, err := dao.GuardCollectionNode.GetMulNodeAndCollectionInfo(nodeList)
			if err != nil {
				return err
			}
			for _, node := range nodeInfo {
				nodes = append(nodes, &mqttV5.ReportNode{
					CollectionId: node.CollectionId,
					CommId:       node.CommId,
					Name:         node.NodeName,
				})
			}
		}
		for _, gw := range mqttV5.ReportServiceGWList {
			if gw.Id == reportId {
				gw.NodeList = nodes
				break
			}
		}
	}
	return nil
}

// GetReportNodeStatus
// @Summary 获取上报节点的状态
// @Description 获取上报节点的状态
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param id path int true "上报节点ID"      example(1)
// @Success 200 {object} response.Response{data=define.GetReportNodeStatusRes}  "成功返回"
// @Router /api/v1/guard/report/node/status/{id} [GET]
func GetReportNodeStatus(data *define.ReportId) (*define.GetReportNodeStatusRes, error) {
	report, err := dao.Report.Get(g.Map{"id": data.Id})
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, gerror.New("上报节点不存在")
	}

	switch report.Protocol {
	case common.ProtocolMqttV5:
		return getMqttV5ReportNodeStatus(data.Id)
	}
	return nil, gerror.New("暂不支持协议")
}

func getMqttV5ReportNodeStatus(reportId uint) (*define.GetReportNodeStatusRes, error) {
	ret := &define.GetReportNodeStatusRes{}
	for _, gw := range mqttV5.ReportServiceGWList {
		if gw.Id == reportId {
			for _, node := range gw.NodeList {
				ret.Total++
				if node.CommStatus == "onLine" {
					ret.CommunicationOnline++
				}
				if node.ReportStatus == "onLine" {
					ret.ReportOnline++
				}
			}
		}
	}
	return ret, nil
}

// GetReportNodeList
// @Summary 上报节点绑定设备的列表
// @Description 上报节点绑定设备的列表
// @X-module  {"name":"guard"}
// @Tags report,20221101NEW
// @Accept json
// @Product json
// @Param id path int true "上报节点ID"      example(1)
// @Success 200 {object} response.Response{data=define.GetReportNodeListRes}  "成功返回"
// @Router /api/v1/guard/report/node/list/{id} [GET]
func GetReportNodeList(data *define.GetReportNodeListReq) (*define.GetReportNodeListRes, error) {
	report, err := dao.Report.Get(g.Map{"id": data.ReportId.Id})
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, gerror.New("上报节点不存在")
	}
	return getReportNodeList(report.Protocol, data)
}

func getReportNodeList(protocol string, data *define.GetReportNodeListReq) (*define.GetReportNodeListRes, error) {
	var (
		start, end int
		ret        = &define.GetReportNodeListRes{}
	)
	switch protocol {
	case common.ProtocolMqttV5:
		for _, gw := range mqttV5.ReportServiceGWList {
			if gw.Id == data.Id {
				if len(gw.NodeList) == 0 {
					break
				}
				ret.Total = len(gw.NodeList)
				start, end = request.SlicePage(data.PageNum, data.PageSize, ret.Total)
				ret.List = gw.NodeList[start:end]
				break
			}
		}

	}
	return ret, nil
}
