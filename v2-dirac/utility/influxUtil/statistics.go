package influxUtil

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

type Statistics struct {
	ChannelDataDay    string `json:"channelDataDay"`
	ChannelDataHour   string `json:"channelDataHour"`
	ChannelDataMinute string `json:"channelDataMinute"`
	HourSuffix        string `json:"hourSuffix"`
	MinuteSuffix      string `json:"minuteSuffix"`
}

var (
	S  Statistics
	dS = Statistics{
		ChannelDataHour:   "channel_data_hour",
		ChannelDataDay:    "channel_data_day",
		ChannelDataMinute: "channelDataMinute",
		HourSuffix:        "_hour",
		MinuteSuffix:      "_minute2",
	}
)

func InitStatistics(ctx context.Context) {
	c, err := g.Cfg().Get(ctx, "influxdb.statistics")
	if err != nil {
		glog.Debug(ctx, "get statistics config failed,err:%v", err)
		S = dS
		return
	}
	err = c.Scan(&S)
	if err != nil {
		glog.Debug(ctx, "init statistics config failed,err:%v", err)
		S = dS
		return
	}
	glog.Debug(ctx, "init statistics ", S)
}
