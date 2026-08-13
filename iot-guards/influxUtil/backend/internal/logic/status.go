package logic

import (
	"baiqingenergy.com/bqComponent/bq-db/influx"
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"influxUtil/api/iflux"
)

func Insert(ctx context.Context, req *iflux.InsertReq) error {
	err := influx.Entity.InsertExec(ctx, req.Channel, nil, append([]map[string]interface{}{}, req.Param))
	if err != nil {
		glog.Errorf(ctx, "iflux:%v", err)
		return err
	}
	return nil
}
