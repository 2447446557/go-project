package message

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
)

// DeviceControl 设备控制
func DeviceControl(ctx context.Context, messageId string, data map[string]interface{}) {
	Pub(ctx, ControlTopic, messageId, data)
	return
}

// UpdateStrategy 策略更新
func UpdateStrategy(ctx context.Context, data map[string]string) {
	glog.Debug(ctx, "UpdateStrategy: ", data)
	err := StrategyEvent.Publish("updateStrategy", data)
	if err != nil {
		glog.Errorf(ctx, "strategy update:%v", err)
		return
	}
}
