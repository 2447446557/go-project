package equipment

import (
	"context"
	"encoding/csv"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"os"
)

type ElectValue struct {
	Value          interface{}
	LastUpdateTime *gtime.Time
}

type ElectValueTemplate struct {
	Name  string        `json:"name"`
	Type  string        `json:"type"`
	Value []*ElectValue `json:"value"`
}

type Equipment struct {
	ChannelId string // channel_id
	Location  string // 安装位置
	UsrFlag   string // 有人服务标识
	Address   string // 电表地址
	Value     map[string]*ElectValueTemplate
	Time      *gtime.Time
}

var EqList []*Equipment

func GetEquipment(ctx context.Context) {
	dir := gfile.SelfDir()
	f, err := os.Open(dir + "/resource/data.csv")
	if err != nil {
		glog.Errorf(ctx, "open file:%v", err)
		return
	}
	defer func(f *os.File) {
		err = f.Close()
		if err != nil {
			glog.Errorf(ctx, "close file failed:%v", err)
		}
	}(f)

	readCsv := csv.NewReader(f)
	data, err := readCsv.ReadAll()
	if len(data) < 1 {
		return
	}

	eq := make([]*Equipment, 0, len(data)-1)

	for i, datum := range data {
		if i == 0 {
			continue
		}
		eq = append(eq, &Equipment{
			ChannelId: datum[0],
			Location:  datum[1],
			UsrFlag:   datum[2],
		})
	}
	EqList = eq
}
