package flux

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/influxdata/influxdb/client/v2"
	"mqSttAgent5/tools/message"
	"sync"
	"testing"
	"time"
)

type influxConfig struct {
	Addr     string
	username string
	password string
	MyDB     []string
}

// 数据写入influxdb的多个库中
func TestInfluxDbs(t *testing.T) {
	host, _ := g.Cfg().Get(ctx, "flux.host")
	user, _ := g.Cfg().Get(ctx, "flux.user")
	password, _ := g.Cfg().Get(ctx, "flux.password")
	dbname, _ := g.Cfg().Get(ctx, "flux.dbname")

	influxCfg := &influxConfig{
		Addr:     host.String(),
		username: user.String(),
		password: password.String(),
		MyDB:     dbname.Strings(),
	}

	coon, err := client.NewHTTPClient(client.HTTPConfig{
		Addr: influxCfg.Addr,
	})
	if err != nil {
		glog.Error(ctx, "conn err:", err)
	}
	defer coon.Close()

	// 使用WaitGroup来同步所有写入操作
	var wg sync.WaitGroup
	wg.Add(len(influxCfg.MyDB))

	// 并发写入到所有数据库
	for _, dbName := range influxCfg.MyDB {
		go func(dbName string) {
			defer wg.Done()
			// 创建写入器
			bp, err := client.NewBatchPoints(client.BatchPointsConfig{
				Database:  dbName,
				Precision: "ns",
			})
			if err != nil {
				glog.Errorf(ctx, "write to dbName:%v, err:%v", dbName, err.Error())
			}

			tags := map[string]string{}
			data := map[string]interface{}{
				"value": 10.8,
			}
			pt, err := client.NewPoint(
				"measurement_test",
				tags,
				data,
				time.Now(),
			)

			bp.AddPoint(pt)
			if err := coon.Write(bp); err != nil {
				glog.Fatalf(ctx, "Error writing to %s: %v", dbName, err)
			}
			fmt.Printf("Successfully write to %s\n", dbName)
		}(dbName)
	}

	// 等待所有写入操作完成
	wg.Wait()

}

func TestSend(t *testing.T) {
	Init()
	message.Init(ctx)
	//message.Sub(ctx)
	data := g.Map{"st": 1, "te": 27.25}
	channel := "532531910112001"
	date := "1719970100190192755"
	WritesPointsByMap(channel, data, date)
}
