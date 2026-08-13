package message

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	ControlTopic  string
	StrategyTopic string
	AlarmTopic    string
)

func initTopic(ctx context.Context) {
	topic, _ := g.Cfg().Get(ctx, "message.topic.control")
	ControlTopic = topic.String()

	strategy, _ := g.Cfg().Get(ctx, "message.topic.strategy")
	StrategyTopic = fmt.Sprintf("%s:record", strategy.String())

	alarm, _ := g.Cfg().Get(ctx, "message.topic.alarm")
	AlarmTopic = alarm.String()
}
