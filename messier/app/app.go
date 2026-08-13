package app

import (
	"context"
	"messier/app/iot"
	"messier/app/iot/guard/device"
	"messier/app/iot/guard/service"
	_ "messier/app/router"
	"messier/app/util/common"
	"messier/app/util/communication"
	"messier/app/util/message"
	"messier/app/util/report"

	"github.com/gogf/gf/os/glog"
)

func Init(ctx context.Context) {
	common.Init()
	iot.Init(ctx)
	report.Init(ctx)
	// 上报规则初始化
	device.InitReport()
	// 心跳通讯初始化
	communication.Init(ctx)
	// 消息初始化
	message.Init(context.TODO())
	// 初始化服务管理
	service.InitServices(ctx)
	// 启动数据同步服务，将设备采集数据同步到ModbusTCP寄存器
	dataSyncService := service.GetDataSyncService()
	err := dataSyncService.Start()
	if err != nil {
		glog.Errorf("启动数据同步服务失败: %v", err)
	} else {
		glog.Info("数据同步服务启动成功")
	}

}
