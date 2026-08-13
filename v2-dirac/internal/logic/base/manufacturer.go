package base

import (
	"context"
	v1 "dirac/api/v1/base/v1"
	"dirac/internal/dao"
	"dirac/internal/model/entity"
	"github.com/gogf/gf/v2/os/glog"
)

func init() {
	v1.RegisterIBaseAPI(Manufacturer())
}

type sManufacturer struct{}

func Manufacturer() *sManufacturer {
	return &sManufacturer{}
}

func (c *sManufacturer) GetManufacturer(ctx context.Context, req *v1.GetManufacturerReq) (*v1.GetManufacturerRes, error) {
	res := &v1.GetManufacturerRes{
		List: []*v1.GetManufacturerInfo{},
	}

	err := dao.Gateway.Ctx(ctx).Scan(&res.List)
	if err != nil {
		glog.Errorf(ctx, "get manufacturer:%v", err)
		return nil, err
	}

	return res, nil
}

// CreateManufacturer @summary 新增云网关
func (c *sManufacturer) CreateManufacturer(ctx context.Context, req *v1.CreateManufacturerReq) (res *v1.CreateManufacturerRes, err error) {
	gateway, err := dao.Gateway.Get(ctx, req.Flag)
	if err != nil {
		return nil, err
	}

	if gateway != nil {
		err = dao.Gateway.Update(ctx, req.Flag, req.Name)
	} else {
		err = dao.Gateway.Insert(ctx, &entity.Gateway{
			Flag: req.Flag,
			Name: req.Name,
		})
	}
	return &v1.CreateManufacturerRes{}, nil
}
