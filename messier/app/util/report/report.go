package report

import (
	"context"
	"messier/app/util/report/mqttV5"
)

type NodeServer interface {
}

// Init 上报节点初始化
func Init(ctx context.Context) {
	mqttV5.Init(ctx)
}
