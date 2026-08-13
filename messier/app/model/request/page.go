package request

import (
	"context"
	"math"
)

const (
	PageSize   = 10
	PageNumber = 1
)

type PageReq struct {
	BeginTime string          `p:"beginTime"` //开始时间
	EndTime   string          `p:"endTime"`   //结束时间
	PageNum   int             `p:"pageNum"`   //当前页码
	PageSize  int             `p:"pageSize"`  //每页数
	Ctx       context.Context `swaggerignore:"true"`
	OrderBy   string          //排序方式
}

func (p *PageReq) Paginate() (limit, offset int) {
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

func SlicePage(page, pageSize, nums int) (sliceStart, sliceEnd int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10 //设置一页默认显示的记录数
	}

	// 总页数
	pageCount := int(math.Ceil(float64(nums) / float64(pageSize)))
	if page > pageCount {
		return 0, 0
	}
	sliceStart = (page - 1) * pageSize
	sliceEnd = sliceStart + pageSize

	if sliceStart > nums {
		return 0, 0
	}
	if sliceEnd > nums {
		sliceEnd = nums
	}
	if pageSize > nums {
		return 0, nums
	}
	return sliceStart, sliceEnd
}
