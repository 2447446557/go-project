package define

type ReportStatus struct {
	Id     uint `json:"id" v:"required#id不能为空"`
	Status int  `json:"status" v:"required|in:1,2#状态不能为空|状态只能为1或2"`
}
