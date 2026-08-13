package service

import (
	"messier-server/app/custom/dao"
	"messier-server/app/custom/model"
)

type brand struct {
}

var Brand = new(brand)

// AddBrand 新增品牌
// @Summary 新增品牌
// @X-module  {"name": "plug"}
// @Tags 品牌,20221216NEW
// @Accept json
// @Produce  json
// @Param data body dao.SysBrandAdd true "品牌属性"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/brand/add [post]
func (s *brand) AddBrand(data *dao.SysBrandAdd) (err error) {
	_, err = dao.SysBrand.Insert(data)
	return
}

// GetBrandById 获取品牌详情信息
// @Summary 获取品牌详情信息
// @X-module  {"name": "plug"}
// @Tags 品牌,20221216NEW
// @Accept json
// @Produce  json
// @Param id query integer true "品牌id"      example(2)
// @Success 0 {object} 	response.Response{data=model.SysBrand} "成功返回"
// @Router /custom/brand/get [get]
func (s *brand) GetBrandById(id int) (brand *model.SysBrand, err error) {
	err = dao.SysBrand.Where("id", id).Scan(&brand)
	return
}

// EditBrand 编辑品牌
// @Summary 编辑品牌
// @X-module  {"name": "plug"}
// @Tags 品牌,20221216NEW
// @Accept json
// @Produce  json
// @Param data body dao.SysBrandEdit true "插件属性"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/brand/edit [put]
func (s *brand) EditBrand(data *dao.SysBrandEdit) error {
	_, err := dao.SysBrand.FieldsEx(dao.SysBrand.C.Id).Where("id", data.Id).
		Update(data)
	return err
}

// DeleteBrand 删除品牌
// @Summary 删除品牌
// @X-module  {"name": "plug"}
// @Tags 品牌,20221216NEW
// @Accept json
// @Produce  json
// @Param id formData integer true "id"      example(2)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/brand/delete [delete]
func (s *brand) DeleteBrand(id int) error {
	var list []*model.SysBrand
	err := dao.SysBrand.Scan(&list)
	if err != nil {
		return err
	}
	children := s.FindSonByParentId(list, id)
	ids := make([]int, 0, len(list))
	for _, v := range children {
		ids = append(ids, v.Id)
	}
	ids = append(ids, id)
	_, err = dao.SysBrand.Where(dao.SysBrand.C.Id+" in (?)", ids).Delete()
	return err
}

func (s *brand) FindSonByParentId(brands []*model.SysBrand, id int) []*model.SysBrand {
	children := make([]*model.SysBrand, 0, len(brands))
	for _, v := range brands {
		if v.ParentId == id {
			children = append(children, v)
			fChildren := s.FindSonByParentId(brands, v.Id)
			children = append(children, fChildren...)
		}
	}
	return children
}

// GetList 获取品牌+型号列表信息
// @Summary 获取品牌+型号列表信息
// @X-module  {"name": "plug"}
// @Tags 品牌,20221216NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=[]model.SysBrand} "成功返回"
// @Router /custom/brand/list [get]
func (s *brand) GetList() ([]*model.SysBrand, error) {
	brandModel := dao.SysBrand.M
	brands := ([]*model.SysBrand)(nil)
	if err := brandModel.Scan(&brands); err != nil {
		return nil, err
	}
	return brands, nil
}

// GetBrandListTree 获取品牌列表树
// @Summary 获取品牌列表树
// @X-module  {"name": "plug"}
// @Tags 品牌,20221216NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=dao.BrandTree} "成功返回"
// @Router /custom/brand/tree [get]
func (s *brand) GetBrandListTree(pid int, list []*model.SysBrand) []*dao.SysBrandTreeRes {
	tree := make([]*dao.SysBrandTreeRes, 0, len(list))
	for _, v := range list {
		if v.ParentId == pid {
			t := &dao.SysBrandTreeRes{
				SysBrand: v,
			}
			child := s.GetBrandListTree(v.Id, list)
			if len(child) > 0 {
				t.Children = child
			}
			tree = append(tree, t)
		}
	}
	return tree
}

func (s *brand) FindParentById(id int) ([]int, error) {
	ids := []int{}
	bra, err := s.GetBrandById(id)
	if err != nil {
		return ids, err
	}
	ids = append(ids, bra.Id)
	if bra.ParentId > 0 {
		pid, err := s.FindParentById(bra.ParentId)
		if err != nil {
			return ids, err
		}
		ids = append(ids, pid...)
	}
	return ids, nil
}
