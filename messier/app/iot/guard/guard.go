package guard

import (
	"messier/app/iot/guard/device"
)

func Init() {
	// 设备模板初始化
	device.Init()
	// 通讯及采集初始化
	device.CollectInterfaceInit()
}
