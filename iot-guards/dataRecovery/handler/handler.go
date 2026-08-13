package handler

import (
	"context"
	"dataRecovery/mqtt"
	"dataRecovery/mysql/dao"
	"dataRecovery/mysql/model/entity"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"time"
)

const Num = 100

type Config struct {
	Deal   bool `json:"deal"`
	Delete bool `json:"delete"`
}

var DataCfg Config

func Init(ctx context.Context) {
	cfg, err := g.Cfg().Get(ctx, "data")
	if err != nil {
		glog.Error(ctx, "get data config err: ", err)
	}

	err = cfg.Scan(&DataCfg)
	if err != nil {
		glog.Error(ctx, "get data config err: ", err)
	}

	if DataCfg.Deal {
		DataDeal(ctx)
	}

	if DataCfg.Delete {
		DelData(ctx)
	}
}

func DataDeal(ctx context.Context) {
	data, err := dao.DataLost.Ctx(ctx).Fields("id").Where(dao.DataLost.Columns().Status, 0).Limit(1).Value()
	id := data.Int()
	for {
		var infos []*entity.DataLost
		// 从MySQL中获取数据，每次取100条数据
		err = dao.DataLost.Ctx(ctx).Where(dao.DataLost.Columns().Status, 0).Where("id >= ?", id).Limit(Num).Scan(&infos)
		if err != nil {
			glog.Error(ctx, "mysql err: ", err)
			return
		}

		// 没有符合条件的数据时，结束
		if len(infos) == 0 {
			return
		}

		id = id + Num

		for _, info := range infos {
			err = mqtt.Send(ctx, info.Topic, info.Message)
			if err != nil {
				continue
			}
			// 标记已成功发送的数据
			_, err = dao.DataLost.Ctx(ctx).Where(dao.DataLost.Columns().Id, info.Id).Data(dao.DataLost.Columns().Status, 1).Update()
			if err != nil {
				glog.Error(ctx, "mysql update err: ", err)
			}
		}
		time.Sleep(1 * time.Second)
	}
}

func DelData(ctx context.Context) {
	// 删除MySQL中已处理的数据
	_, err := dao.DataLost.Ctx(ctx).Where(dao.DataLost.Columns().Status, 1).Delete()
	if err != nil {
		glog.Error(ctx, "mysql delete data err: ", err)
		return
	}
}
