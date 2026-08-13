package nbe0923

import (
	"fmt"

	"github.com/baiqingenergy/guards/internal/app/nb/platform"
	"github.com/baiqingenergy/guards/internal/pkg/dingx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
)

// 全局配置（由 service 启动时注入，替代原 gcfg 全局读取）
var (
	// DingToken 钉钉机器人 access token
	DingToken string
	// NSQAddr NSQ HTTP 地址（如 http://127.0.0.1:4151）
	NSQAddr string
	// NSQTopic 生产 topic
	NSQTopic string
	// NSQSaveProd 是否发布生产数据
	NSQSaveProd bool
	// NSQSaveProject 是否按项目发布
	NSQSaveProject bool
	// NSQTestTopic 测试 topic
	NSQTestTopic string
	// NSQSaveTest 是否发布测试数据
	NSQSaveTest bool

	// platCli 平台 API 客户端
	platCli = platform.New()
)

// log 全局日志（原 glog 别名，包内各文件共用）
var log = logx.S

// sendDingding 钉钉通知（token 为空时静默跳过）。
func sendDingding(msg string) error {
	if DingToken == "" {
		return nil
	}
	return dingx.SendDingding(DingToken, msg)
}

// sendToNsq 发布生产消息。
func sendToNsq(message string) bool {
	if !NSQSaveProd {
		return false
	}
	return nsqPub(NSQTopic, message)
}

// sendToNsqPrjData 按项目 id 发布。
func sendToNsqPrjData(message string, prjId int) bool {
	if !NSQSaveProject {
		return false
	}
	return nsqPub(fmt.Sprintf("project%d", prjId), message)
}

// sendToNsqTestData 发布测试消息。
func sendToNsqTestData(message string) bool {
	if !NSQSaveTest {
		return false
	}
	return nsqPub(NSQTestTopic, message)
}

// nsqPub 通过 NSQ HTTP API 发布。
func nsqPub(topic, message string) bool {
	if NSQAddr == "" {
		return false
	}
	logx.S.Debugf("SendToNsq %v, %v", topic, message)
	ok := platCli.SendToNsqTestData(NSQAddr, topic, message)
	if !ok {
		logx.S.Errorf("%v SendToNsq error", topic)
	}
	return ok
}
