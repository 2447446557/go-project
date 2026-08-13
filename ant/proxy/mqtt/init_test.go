package mqtt

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"testing"
)

func TestInit(t *testing.T) {
	Init(context.Background())
	for s, clientCfg := range ClientMap {
		glog.Debugf(context.Background(), "%s: %v", s, clientCfg)
	}
}
