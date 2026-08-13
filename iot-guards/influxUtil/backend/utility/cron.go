package utility

import (
	"baiqingenergy.com/bqComponent/bq-db/influx"
	"context"
	"encoding/csv"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"os"
	"sync"
	"time"
)

var (
	GateWayList = make([]string, 0)
)

type ChannelId struct {
	Channel  string      `json:"channel"`
	Location string      `json:"location"`
	Gateway  string      `json:"gateway"`
	Time     *gtime.Time `json:"time"`
	Status   string      `json:"status"`
}

func Init(ctx context.Context) {
	cron, _ := g.Cfg().Get(ctx, "cron.express")
	if cron == nil {
		glog.Errorf(ctx, "cron.express  not config")
	}
	go Do(ctx)
	gcron.Add(ctx, cron.String(), func(ctx context.Context) {
		Do(ctx)
	})
}

func Do(ctx context.Context) {
	var (
		wg      sync.WaitGroup
		channel = GetChannel(ctx)
	)

	for _, s := range channel {
		wg.Add(1)
		go func(channel *ChannelId) {
			defer wg.Done()
			updateStatus(ctx, channel)
		}(s)
		wg.Wait()
	}
}

func updateStatus(ctx context.Context, channel *ChannelId) {
	q, err := influx.Entity.QueryExec(fmt.Sprintf(`SELECT * FROM "%v" ORDER BY time DESC limit 1 TZ('Asia/Shanghai')`, channel.Channel))
	if err != nil {
		glog.Errorf(ctx, "iflux err:%v", err)
	}

	v := influx.GetMulSeriesData(&q)
	if len(v) == 0 {
		channel.Status = "none"
		channel.Time = gtime.Now()
		_ = gcache.Set(ctx, fmt.Sprintf("influx_status_%v", channel.Channel), channel, 0)
		return
	}
	for _, i := range v {
		if len(i) == 0 {
			continue
		}
		t := gconv.GTime(i[0]["time"])
		if gtime.Now().Add(-2 * time.Hour).Before(t) {
			channel.Status = "online"
		} else {
			channel.Status = "offline"
		}
		channel.Time = t
		_ = gcache.Set(ctx, fmt.Sprintf("influx_status_%v", channel.Channel), channel, 0)
	}
}

func GetChannel(ctx context.Context) []*ChannelId {
	self := gfile.SelfDir()
	f, err := os.Open(self + "/resource/channel.csv")
	if err != nil {
		glog.Errorf(ctx, "open file:%v", err)
		return nil
	}
	defer f.Close()
	readCsv := csv.NewReader(f)

	data, err := readCsv.ReadAll()

	var (
		res = make([]*ChannelId, 0, len(data))
	)
	mapGateWay := map[string]struct{}{}
	gateWayList := []string{}
	for _, row := range data {
		if len(row) < 3 {
			continue
		}
		if _, ok := mapGateWay[row[2]]; !ok {
			mapGateWay[row[2]] = struct{}{}
			gateWayList = append(gateWayList, row[2])
		}
		res = append(res, &ChannelId{
			Channel:  row[0],
			Location: row[1],
			Gateway:  row[2],
		})
	}
	GateWayList = gateWayList
	return res
}
