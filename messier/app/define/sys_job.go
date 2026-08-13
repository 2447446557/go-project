package define

import "messier/app/model"

type JobList struct {
	Total int             `json:"total"`       // 总数
	Page  int             `json:"currentPage"` // 分页数
	List  []*model.SysJob `json:"list"`        // 用户列表
}
