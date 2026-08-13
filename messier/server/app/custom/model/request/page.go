package request

const (
	PageSize   = 10
	PageNumber = 1
)

type Page struct {
	PageSize int `json:"page_size"` // 每页数量
	PageNum  int `json:"page_num"`  // 当前页码
}

func (p *Page) Paginate() (limit, offset int) {
	if p.PageNum == 0 {
		p.PageNum = PageNumber
	}
	if p.PageSize == 0 {
		p.PageSize = PageSize
	}
	limit = p.PageSize
	offset = p.PageSize * (p.PageNum - 1)
	return limit, offset
}
