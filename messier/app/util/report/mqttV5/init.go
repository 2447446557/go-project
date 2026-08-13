package mqttV5

import (
	"context"
	"messier/app/dao"
	"messier/app/iot/guard/device"
	"messier/app/iot/guard/eventBus"
	"messier/app/util/common"
	"messier/app/util/report/util"

	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/util/gconv"
)

func Init(ctx context.Context) {
	// 初始化优雅关闭机制
	InitGracefulShutdown()

	// 1 获取配置
	ok := loadConfig(ctx)
	if !ok {
		return
	}

	// 2 连接服务
	for _, gw := range ReportServiceGWList {
		if gw.Status != 1 {
			continue
		}

		var err error
		gw.NodeList, err = getNodeList(gw.Id)
		if err != nil {
			continue
		}
		err = gw.connect()
		if err != nil {
			continue
		}
		if gw.Enable {
			gw.ReportStatus = "onLine"
			// 系统初始化时查看是否存在数据，如果存在继续上传
			go ReportService(ctx, gw)
		}
		go gw.monitorConnection()

	}
	go GetControl()
	go StartMetrics()
}

func getNodeList(gwId uint) ([]*ReportNode, error) {
	node, err := dao.ReportNode.GetNodeListByReportId(gwId)
	if err != nil {
		return nil, err
	}

	ret := make([]*ReportNode, 0, len(node))
	for _, info := range node {
		ret = append(ret, &ReportNode{
			Name:         info.NodeName,
			CollectionId: info.CollectionId,
			CommId:       info.CommId,
		})
	}
	return ret, nil
}

func loadConfig(ctx context.Context) bool {
	config, ok := util.LoadConfig(common.ProtocolMqttV5)
	if !ok {
		return false
	}
	err := gconv.Scan(config, &ReportServiceGWList)
	if err != nil {
		glog.Errorf("parse struct failed,err:%v", err)
		return false
	}

	for _, gw := range ReportServiceGWList {
		gw.Ctx = ctx
	}
	return true
}

// 校验存在的数据并上报

func ReportService(ctx context.Context, gw *ReportServiceGW) {
	//订阅采集接口消息
	device.CollectInterfaceMap.Lock.Lock()
	for _, coll := range device.CollectInterfaceMap.Coll {
		sub := eventBus.NewSub()
		coll.CollEventBus.Subscribe("onLine", sub)
		coll.CollEventBus.Subscribe("offLine", sub)
		coll.CollEventBus.Subscribe("updateStatus", sub)
		coll.CollEventBus.Subscribe("updateVariables", sub)
		go gw.ProcessCollEvent(sub)
	}
	device.CollectInterfaceMap.Lock.Unlock()
}
