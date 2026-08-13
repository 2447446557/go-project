package service

import (
	"context"
	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/gctx"
	"github.com/gogf/gf/os/glog"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"
	"messier/cron"
)

type lost struct {
}

var Lost = new(lost)

func (s *lost) GetLostData(req *define.ListReq) (res *define.ListRes, err error) {
	res = &define.ListRes{
		Page: req.PageNum,
	}
	list := make([]*model.DataLost, 0)
	start := (req.PageNum - 1) * req.PageSize

	where := make(map[string]interface{})
	if req.Status != 2 {
		where["status"] = req.Status
	}
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		count, err := dao.DataLost.Ctx(gctx.New()).Where(where).Count()
		if err != nil {
			glog.Error("get total count failed err: ", err)
			return err
		}
		res.Total = count
		err = dao.DataLost.Ctx(gctx.New()).Where(where).Limit(start, req.PageSize).Scan(&list)
		if err != nil {
			glog.Error("get list data failed err: ", err)
			return err
		}
		res.List = list
		return nil
	})

	return
}

func (s *lost) SendLostData(req *define.DealReq) (err error) {
	if len(req.Ids) == 0 {
		return
	}

	// 上报数据
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		list := make([]*model.DataLost, 0)
		err = dao.DataLost.Ctx(gctx.New()).WhereIn(dao.DataLost.Columns.Id, req.Ids).Scan(&list)
		if err != nil {
			glog.Error("get list data failed err: ", err)
			return err
		}
		if len(list) == 0 {
			glog.Warning("无效id")
			return nil
		}
		err = cron.SendData(ctx, list)
		if err != nil {
			glog.Error("send lost data failed err: ", err)
			return err
		}
		return nil
	})

	return
}

func (s *lost) DelLostData(req *define.DealReq) (err error) {
	_, err = dao.DataLost.Ctx(gctx.New()).WhereIn("id", req.Ids).Delete()
	if err != nil {
		glog.Error("delete data err: ", err)
	}
	return
}
