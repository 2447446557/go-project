package main

import (
	"context"
	"mqSttAgent5/handler"
	"mqSttAgent5/tools/flux"
	influxdb3 "mqSttAgent5/tools/flux/v3"
	"mqSttAgent5/tools/message"
	"mqSttAgent5/tools/mysql"
	"mqSttAgent5/tools/redis"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	log "github.com/gogf/gf/v2/os/glog"
)

// 版本信息
var (
	AppName   string
	Version   string
	BuiltTime string
	CommitID  string
)

func main() {
	ctx := context.Background()
	//日志
	log.SetFlags(log.F_TIME_DATE | log.F_TIME_MILLI | log.F_FILE_SHORT)
	//打印启动信息
	if len(AppName) == 0 {
		log.Info(ctx, "mqSttAgent5 dev")
	} else {
		log.Info(ctx, AppName, " ", Version, " ", BuiltTime, " ", CommitID)
	}

	//log.Info(ctx, fmt.Sprintf("Copyright © 2015 - %d Zhonghetk Technology Ltd,.", time.Now().Year()))
	log.Info(ctx, "RPG start...")

	logLevel, _ := g.Cfg().Get(ctx, "logLevel")
	_ = log.SetLevelStr(logLevel.String())

	flux.Init()
	if message.DataEnable.Bool() || message.StatusEnable.Bool() {
		message.Init(ctx)
	}
	flux.NewInfluxDBClient(ctx)

	influxdb3.Init(ctx)
	influxdb3.NewInfluxDBClient(ctx)

	mysql.Init(ctx)
	handler.InitConfig()
	//if handler.MqttConfigInfo.LatestEnable {
	//	//启用latest存储
	//	err := redb.InitRedb()
	//	if err != nil {
	//		//主业务为mqtt消息处理，
	//		//但是初始化失败，退出程序
	//		return
	//	}
	//}
	redis.Init(ctx)

	handler.InitOps(ctx)
	handler.NewQueueManager(ctx, time.Duration(handler.Interval)*time.Second)

	//mqtt
	handler.New(gctx.New())
}
