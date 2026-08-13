package task

import (
	"context"
	"dirac/utility/task/strategy"
)

func Init(ctx context.Context) {
	strategy.Init(ctx)
	go strategy.InitEvent(ctx)
	go strategy.DoStrategy(ctx)
}
