package handler

import (
	"fmt"
	"mqSttAgent5/tools/flux"
	"mqSttAgent5/tools/libs"
	"mqSttAgent5/tools/mysql"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
)

func TestProcess(t *testing.T) {
	flux.Init()
	InitOps(ctx)
	NewQueueManager(ctx, 10*time.Second)
	for i := 0; i < 100; i++ {
		random := float64(grand.N(150, 350)) / 10
		data := fmt.Sprintf("st,1;te,%v", random)
		messageInfo := map[string]string{
			"version":   "HX01,stt",
			"projectId": "test",
			"channel":   "9992552550010001",
			"date":      gtime.Now().String(),
			"data":      data,
		}
		dataDeal := libs.AnalysisSttDataString(data)
		qm.Enqueue(dataDeal, messageInfo, &mysql.Info{Topic: "test", Message: "message"})
		time.Sleep(3 * time.Second)
	}
}
