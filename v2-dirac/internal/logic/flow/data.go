package flow

import (
	"baiqingenergy.com/bqComponent/bq-db/influx"
	"context"
	v1 "dirac/api/v1/flow"
	"fmt"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"strings"
)

func init() {
	v1.RegisterIRealTimeDataAPI(RealTimeData())
}

type sRealTimeData struct{}

func RealTimeData() *sRealTimeData {
	return &sRealTimeData{}
}

// @summary 新增实时数据
func (c *sRealTimeData) CreateRealTimeData(ctx context.Context, req *v1.CreateRealTimeDataReq) (*v1.CreateRealTimeDataRes, error) {
	var (
		data   = map[string]interface{}{}
		dbName = influx.Entity.Cfg.DBName
	)

	if len(req.DatabaseName) > 0 {
		dbName = req.DatabaseName
	}

	for s, i := range *req.Data {
		if s == "st" {
			data[s] = gconv.Int(i)
		} else {
			data[s] = gconv.Float64(i)
		}
	}
	data["time"] = gtime.NewFromTimeStamp(int64(req.Date))
	err := influx.NewFromDBName(dbName).InsertExec(ctx, req.Channel, map[string]string{}, []map[string]interface{}{data})
	if err != nil {
		return nil, err
	}

	_, err = g.Redis("realData").Set(ctx, fmt.Sprintf("data:real:%v", req.Channel), data)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

// @summary 新增手工抄表实时数据
func (c *sRealTimeData) ManualReadData(ctx context.Context, req *v1.ManualReadDataReq) (*v1.ManualReadDataRes, error) {
	var (
		dbName = influx.Entity.Cfg.DBName
		err    error
	)
	glog.Debugf(ctx, "新增手工抄表实时数据", req)
	if len(req.DatabaseName) > 0 {
		dbName = req.DatabaseName
	}
	entity := influx.NewFromDBName(dbName)

	if len(req.Sql) != 0 {
		for _, s := range strings.Split(req.Sql, ";") {
			// 执行接收到的sql
			_, err = entity.QueryExec(s)
			if err != nil {
				glog.Error(ctx, "手工抄表实时数据执行接收到的sql失败")
				return nil, err
			}
		}
	}

	if len(*req.Data) == 0 {
		return nil, err
	}
	var data = map[string]interface{}{}
	for s, i := range *req.Data {
		if s == "st" {
			data[s] = gconv.Int(i)
		} else if s != "time" {
			data[s] = gconv.Float64(i)
		} else {
			data[s] = i
		}
	}
	var tag = map[string]string{}
	if req.Tag != nil {
		for s, i := range *req.Tag {
			tag[s] = gconv.String(i)
		}
	}
	// 数据落盘
	err = entity.InsertExec(ctx, req.Channel, tag, []map[string]interface{}{data})
	if err != nil {
		glog.Errorf(ctx, "手工抄表实时数据落盘失败，channel: %s, data:%v", req.Channel, data)
		return nil, err
	}
	_, err = g.Redis("realData").Set(ctx, fmt.Sprintf("data:real:%v", req.Channel), data)
	if err != nil {
		return nil, err
	}
	return nil, err
}
