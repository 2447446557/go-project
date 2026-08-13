package parse_sjwh

import (
	"context"
	"encoding/csv"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/glog"
	"os"
)

type D struct {
	ChannelId string `json:"channelId"`
	Id        string `json:"id"`
}

var Device []D

func Init(ctx context.Context) {
	self := gfile.SelfDir()
	f, err := os.Open(self + "/resource/山东柏清-什锦文化4G时控器.csv")
	if err != nil {
		glog.Errorf(ctx, "open file:%v", err)
		return
	}
	defer f.Close()
	readCsv := csv.NewReader(f)
	data, err := readCsv.ReadAll()
	for _, row := range data {
		Device = append(Device, D{
			ChannelId: row[0],
			Id:        row[1],
		})
		MapReportData[row[0]] = &Report{
			Channel: row[1],
		}
	}

}
