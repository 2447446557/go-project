package define

import "messier/app/model"

type ListReq struct {
	PageNum  int `json:"pageNum"`  // 页码
	PageSize int `json:"pageSize"` // 一页数据个数
	Status   int `json:"status"`   // 0未上报，1已上报, 2全部
}

type ListRes struct {
	Total int               `json:"total"` // 总数
	Page  int               `json:"page"`  // 分页数
	List  []*model.DataLost `json:"list"`  // 列表
}

type DealReq struct {
	Ids []int `json:"ids"` // 上报/删除数据
}
