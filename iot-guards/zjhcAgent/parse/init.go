package parse

import (
	"context"
	"encoding/csv"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"os"
	"sync"
	"time"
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

type ElectUpload struct {
	DotInt  int                            // 电量小数位数
	Value   map[string]*ElectValueTemplate `json:"value"`
	IMEL    string                         // IMEL
	CCID    string                         // CCID
	Time    *gtime.Time                    `json:"time"`
	Address string                         `json:"-"`
	Channel string                         `json:"-"`
}

var (
	M          = map[string]*ElectUpload{}
	mu         sync.Mutex
	mapChannel = map[string]string{}
)

// Init 初始化 channel 对应的地址信息
func Init(ctx context.Context) {
	initLocalChannelInfo(ctx)

	InitTimingDataAcquisition()
}

func initLocalChannelInfo(ctx context.Context) {
	self := gfile.SelfDir()
	f, err := os.Open(self + "/resource/山东柏清-浙江弘倡三相电表.csv")
	if err != nil {
		glog.Errorf(ctx, "open file:%v", err)
		return
	}
	defer f.Close()
	readCsv := csv.NewReader(f)

	data, err := readCsv.ReadAll()
	for _, row := range data {
		mapChannel[row[0]] = row[2]
	}
}

func (u ElectUpload) Close() bool {
	if u.Time != nil && gtime.Now().Add(-30*time.Minute).Before(u.Time) {
		return true
	}
	return false
}
