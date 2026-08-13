package define

import (
	"messier/app/model/request"
	"messier/app/util/report/mqttV5"
)

type ReportId struct {
	Id uint `json:"id"` // 报警节点ID
}

type Node struct {
	NodeId   uint   `json:"nodeId"`
	NodeName string `json:"nodeName"`
	IsBind   bool   `json:"isBind"`
}

type Collection struct {
	CollId   uint   `json:"collId"`
	CollName string `json:"collName"`
	ReportId uint   `json:"reportId"`
}

type ReportNode struct {
	Node
	Collection
}

type GetReportList struct {
	Collection
	List []*Node `json:"list"`
}

type GetReportListArray []GetReportList

func (a GetReportListArray) Len() int {
	return len(a)
}
func (a GetReportListArray) Swap(i, j int) {
	a[i], a[j] = a[j], a[i]
}
func (a GetReportListArray) Less(i, j int) bool {
	return a[j].CollId < a[i].CollId
}

type ReportBindDeviceNodeRes struct {
	ReportId uint   `json:"reportId"` // 上报节点ID
	NodeList []uint `json:"nodeList"` // 节点列表
}

type GetReportNodeListReq struct {
	ReportId
	request.Page
}

type GetReportNodeStatusRes struct {
	Total               int `json:"total"`               // 上报总数
	CommunicationOnline int `json:"communicationOnline"` // 通讯在线
	ReportOnline        int `json:"reportOnline"`        // 上报在线
}

type GetReportNodeListRes struct {
	Total int                  `json:"total"`
	List  []*mqttV5.ReportNode `json:"list"`
}
