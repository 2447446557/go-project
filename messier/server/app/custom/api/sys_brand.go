package api

import (
	"messier-server/app/custom/dao"
	"messier-server/app/custom/model"
	"messier-server/app/custom/service"
	"messier-server/app/system/api"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type brand struct {
	api.SystemBase
}

var Brand = new(brand)

// List 部门列表
func (c *brand) List(r *ghttp.Request) {
	if list, err := service.Brand.GetList(); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		if list != nil {
			c.SusJsonExit(r, list)
		} else {
			c.SusJsonExit(r, []*model.SysBrand{})
		}
	}
}

func (c *brand) Add(r *ghttp.Request) {
	var data *dao.SysBrandAdd
	if err := r.Parse(&data); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	if err := service.Brand.AddBrand(data); err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "添加成功")
}

func (c *brand) Get(r *ghttp.Request) {
	id := r.GetInt("id")
	if id == 0 {
		c.FailJsonExit(r, "参数错误")
	}
	if brand, err := service.Brand.GetBrandById(id); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, brand)
	}
}

func (c *brand) Edit(r *ghttp.Request) {
	var data *dao.SysBrandEdit
	if err := r.Parse(&data); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	if err := service.Brand.EditBrand(data); err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "编辑成功")
}

func (c *brand) Delete(r *ghttp.Request) {
	id := r.GetInt("id")
	if id == 0 {
		c.FailJsonExit(r, "删除失败")
	}
	err := service.Brand.DeleteBrand(id)
	if err != nil {
		c.FailJsonExit(r, "删除失败")
	}
	c.SusJsonExit(r, "删除成功")
}

func (c *brand) TreeSelect(r *ghttp.Request) {
	//获取正常状态数据
	list, err := service.Brand.GetList()
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	dList := service.Brand.GetBrandListTree(0, list)
	res := dao.BrandTree{
		Brands: dList,
	}
	c.SusJsonExit(r, res)
}
