package mqttV5

import (
	"github.com/gogf/gf/os/gctx"
	"testing"
	"time"

	"github.com/eclipse/paho.golang/paho"

	_ "github.com/logoove/sqlite"
)

func TestMqtt(t *testing.T) {
	Init(gctx.New())
}

// bug(4563) mqtt 重新连接，当客户端断开或者TCP连接失败时
func TestBug4563(t *testing.T) {
	Init(gctx.New())
	go func() {
		for {
			time.Sleep(2 * time.Second)
			for _, gw := range ReportServiceGWList {
				if gw.Status == 1 && gw.Enable == true {
					gw.Param.Client.Disconnect(&paho.Disconnect{})
				}
			}
		}

	}()
	for i := 0; i < 100; i++ {
		time.Sleep(1 * time.Millisecond)
		SendMessage("data", "te,1")
	}
}
