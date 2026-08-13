package iot

import (
	"context"
	"messier/app/iot/guard"
)

func Init(ctx context.Context) {
	guard.Init()
}
