package define

import "messier/app/model"

type OperaLogList struct {
	Total        int                 `json:"total"`       // 总数
	Page         int                 `json:"currentPage"` // 分页数
	OperaLogList []*model.SysOperLog `json:"list"`        // 操作日志列表
}
