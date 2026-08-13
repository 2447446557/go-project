package define

import "messier/app/model"

type DictList struct {
	Total int                         `json:"total"` // 总数
	Page  int                         `json:"page"`  // 分页数
	List  []*model.SysDictTypeInfoRes `json:"list"`  // 列表
}

type DictDataList struct {
	Total int                  `json:"total"`       // 总数
	Page  int                  `json:"currentPage"` // 分页数
	List  []*model.SysDictData `json:"list"`        // 列表
}
