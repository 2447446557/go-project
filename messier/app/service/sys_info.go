package service

import (
	"messier/app/dao"
	"messier/app/model"
)

type info struct {
}

var SysInfo = new(info)

func (i *info) GetModelsByCateIds(cateIds []int) (models []*model.SysModelInfo, err error) {
	return dao.SysModelInfo.GetModelsByCateIds(cateIds)
}
