package service

import (
	"testing"
)

// TestProcessControlCommand 测试处理控制指令
func TestProcessControlCommand(t *testing.T) {
	// 创建数据同步服务实例
	dataSyncService := GetDataSyncService()
	if dataSyncService == nil {
		t.Fatal("数据同步服务初始化失败")
	}

	// 测试处理控制指令
	serviceId := 1
	addr := uint16(30001)
	value := uint16(100)

	err := dataSyncService.processControlCommand(serviceId, addr, value)
	if err != nil {
		t.Logf("处理控制指令失败: %v", err)
	} else {
		t.Logf("处理控制指令成功")
	}
}

// TestTriggerControlEvent 测试触发控制事件
func TestTriggerControlEvent(t *testing.T) {
	// 测试触发控制事件
	serviceId := 1
	addr := uint16(30001)
	value := uint16(100)

	triggerControlEvent(serviceId, addr, value)
	t.Logf("触发控制事件完成")
}
