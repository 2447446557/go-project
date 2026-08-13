package message

import "dirac/utility/eventBus"

var (
	StrategyEvent = eventBus.NewBus() // 策略更新相关的事件
)
