package send

import (
	"crypto/md5"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/net/context"
	"strings"
	"usrAgent/equipment"
	"usrAgent/mqtt/local"
)

func Send(usrFlag string) {
	// 1 获取报文
	message := getMessage(usrFlag)
	// 2 上传报文
	local.Send("realTimeData", message)
}

func getMessage(usrFlag string) []byte {
	var p *equipment.Equipment
	for _, e := range equipment.EqList {
		if e.UsrFlag == usrFlag {
			p = e
		}
	}
	if p == nil {
		return nil
	}

	latestData, lastUpdate := getLatestData(p)
	if len(latestData) == 0 || lastUpdate == nil {
		return nil
	}

	messageStr := "bq00,stt" + ":" + p.ChannelId + ":" + strings.Join(latestData, ";") + ":" + fmt.Sprintf("%v", lastUpdate.UnixNano()) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5
	p.Time = gtime.Now()
	return []byte(messageStrSrc)
}

func getLatestData(p *equipment.Equipment) ([]string, *gtime.Time) {
	var (
		lastUpdate         *gtime.Time
		col                = len(p.Value)
		dataStrArrangement []string
	)

	for _, v := range p.Value {
		if len(v.Value) == 0 {
			glog.Error(context.TODO(), "[usrAgent] elect lack parts fields ", v.Type)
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
