package parse

import (
	"context"
	"crypto/md5"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"strings"
	"zjhcAgent/mqtt"
)

const DefaultChannel = "zjhc_elect"

// send
func send(ctx context.Context, address string) {
	// 1 获取报文
	message := getMessage(address)
	// 2 上传报文
	mqtt.Pub(ctx, "realTimeData", message)
}

func getMessage(address string) []byte {
	mu.Lock()
	p := M[address]
	mu.Unlock()
	if p == nil {
		return nil
	}
	latestData, lastUpdate := getLatestData(p)
	if len(latestData) == 0 || lastUpdate == nil {
		return nil
	}

	channel := fmt.Sprintf("%v_%v", DefaultChannel, p.Address)
	if len(p.Channel) > 0 {
		channel = p.Channel
	}
	messageStr := "bq00,stt" + ":" + channel + ":" + strings.Join(latestData, ";") + ":" + fmt.Sprintf("%v", lastUpdate.UnixNano()) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5
	p.Time = gtime.Now()
	return []byte(messageStrSrc)
}

func getLatestData(p *ElectUpload) ([]string, *gtime.Time) {
	var (
		lastUpdate         *gtime.Time
		col                = len(p.Value)
		dataStrArrangement []string
	)

	for _, v := range p.Value {
		if len(v.Value) == 0 {
			glog.Error(context.TODO(), "[zjhcAgent] elect lack parts fields ", v.Type)
			continue
		}

		dataStrArrangement = append(dataStrArrangement, fmt.Sprintf("%v,%v", v.Type, v.Value[len(v.Value)-1].Value))

		if lastUpdate == nil {
			lastUpdate = v.Value[len(v.Value)-1].LastUpdateTime
		} else if v.Value[len(v.Value)-1].LastUpdateTime.After(lastUpdate) {
			lastUpdate = v.Value[len(v.Value)-1].LastUpdateTime
		}

		if v.Type == "ep" {
			dataStrArrangement = append(dataStrArrangement, fmt.Sprintf("%v,%v", "value", v.Value[len(v.Value)-1].Value))
		}
	}
	if len(dataStrArrangement) != col+1 || lastUpdate == nil {
		return nil, nil
	}
	return dataStrArrangement, lastUpdate
}
