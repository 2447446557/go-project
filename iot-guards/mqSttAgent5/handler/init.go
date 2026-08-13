package handler

import (
	"context"
	"github.com/gogf/gf/v2/container/glist"
	"os"
	"os/signal"
	"syscall"
)

const (
	Kill = iota // 0 结束客户端
)

var (
	consumers      glist.List
	MqttConfigInfo *MqttConfig
)

// New 默认创建一个线程池，生成一定数量的客户端
func New(ctx context.Context) {
	go NewMqttClient(ctx)
	ic := make(chan os.Signal, 1)
	signal.Notify(ic, os.Interrupt, syscall.SIGTERM)
	for {
		<-ic
		consumers.IteratorAsc(func(e *glist.Element) bool {
			if e == nil || e.Value == nil {
				return false
			}
			consumer := e.Value.(chan int)
			consumer <- Kill
			return true
		})
		break
	}
}
