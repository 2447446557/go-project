package cron

import (
	"baiqingenergy.com/bqComponent/bq-db/influx"
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"testing"
)

var ctx = context.Background()

func Test_Cq(t *testing.T) {
	influxInit(ctx)
	InitCqCfg(ctx)
	ReExecute(ctx, "long")
}

func influxInit(ctx context.Context) {
	url, err := g.Cfg().Get(context.TODO(), "influxdb.default.link")
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
	}

	dbName, err := g.Cfg().Get(context.TODO(), "influxdb.default.dbname")
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
	}

	var cfg influx.Config
	val, err := g.Cfg().Get(context.TODO(), "influxdb.config", cfg)
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
	}
	_ = val.Scan(&cfg)

	err = influx.New(url.String(), dbName.String(), cfg)
	if err != nil {
		glog.Errorf(ctx, "init influx:%v", err)
	}
}
