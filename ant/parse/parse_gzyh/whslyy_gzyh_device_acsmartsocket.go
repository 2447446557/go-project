package parse_gzyh

import (
	"context"
	"crypto/md5"
	"fmt"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"strings"
	"sync"
)

var (
	mapACSmartSocket = map[string]*Device{}
	muACSmartSocket  sync.Mutex
)

// NewACSmartSocketPropertyTemplate 在这里添加你想要的属性
func NewACSmartSocketPropertyTemplate() []*Property {
	return []*Property{
		{
			Name:  "电压",
			Flag:  "u",
			Value: NewACSmartSocketPropertyValue(),
		}, {
			Name:  "电流",
			Flag:  "i",
			Value: NewACSmartSocketPropertyValue(),
		}, {
			Name:  "功率",
			Flag:  "p",
			Value: NewACSmartSocketPropertyValue(),
		}, {
			Name:  "开关",
			Flag:  "st",
			Value: NewACSmartSocketPropertyValue(),
		}, {
			Name:  "电量",
			Flag:  "ep",
			Value: NewACSmartSocketPropertyValue(),
		}, {
			Name:  "运行时长",
			Flag:  "rt_minute",
			Value: NewACSmartSocketPropertyValue(),
		},
	}
}

func NewACSmartSocketPropertyValue() []*PropertyValue {
	return make([]*PropertyValue, 0)
}

// getACSmartSocketPayloadParse 解析 payload 字节流
func getACSmartSocketPayloadParse(payload string) (map[string]interface{}, bool) {
	var (
		finish   bool
		d        map[string]interface{}
		byteData = getBytes(payload)
	)
	switch len(byteData) {
	case 21:
		d = ACSmartSocket0x0301(byteData)
	case 85:
		d = ACSmartSocket0x0302(byteData)
		finish = true
	}
	finish = true
	return d, finish
}

func ACSmartSocket0x0301(data []byte) map[string]interface{} {
	res := map[string]interface{}{}
	// 电压 v
	start, end := getByteStartAndEnd(1, 1)
	d := fmt.Sprintf("%02X", data[start:end])
	res["u"] = SaveTwoDecimal(2, float64(getDec(d))*0.1)

	// 电流 mA
	start, end = getByteStartAndEnd(4, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["i"] = SaveTwoDecimal(2, float64(getDec(d))*0.001)

	// 功率 *10 W
	start, end = getByteStartAndEnd(7, 2)
	d = fmt.Sprintf("%02X", data[start:end])
	res["p"] = SaveTwoDecimal(2, float64(getDec(d))*0.1)

	return res
}

func ACSmartSocket0x0302(data []byte) map[string]interface{} {
	res := map[string]interface{}{}

	// 继电器开关	331	14B	2
	start, end := getByteStartAndEnd(32, 1)
	d := fmt.Sprintf("%02X", data[start:end])
	res["st"] = float64(getDec(d))

	// 总已用电量H	333	14D	2
	// 总已用电量L	334	14E	2
	start, end = getByteStartAndEnd(34, 2)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ep"] = SaveTwoDecimal(2, float64(getDec(d))*0.1)

	// 用电时长H	337
	// 用电时长L	338 4162
	// 01030400001054F60C
	start, end = getByteStartAndEnd(38, 2)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_minute"] = float64(getDec(d))
	return res
}

func doProcessACSmartSocket(ctx context.Context, data *Data) ([]byte, bool) {
	checkAndInitACSmartSocketDevice(data.Mac, data.Channel, NewACSmartSocketPropertyTemplate())
	muACSmartSocket.Lock()
	value := mapACSmartSocket[data.Mac].Value.([]*Property)
	muACSmartSocket.Unlock()

	// 1 更新数据
	parse, finish := getACSmartSocketPayloadParse(data.Payload)
	for _, p := range value {
		if val, ok := parse[p.Flag]; ok {
			p.Value = append(p.Value, &PropertyValue{
				Value:          val,
				LastUpdateTime: gtime.Now(),
			})
			if len(p.Value) > 10 {
				p.Value = p.Value[len(p.Value)-10:]
			}
		}
	}

	muACSmartSocket.Lock()
	mapACSmartSocket[data.Mac].Value = value
	muACSmartSocket.Unlock()

	// 2 如果是当前最后一步，那么就组装数据并返回。
	if finish {
		return pushACSmartSocketData(data)
	}
	return gconv.Bytes(data.Payload), false
}

// pushACSmartSocketData 组装成网关能够解析的数据
func pushACSmartSocketData(data *Data) ([]byte, bool) {
	var dataStrArrangement []string

	muACSmartSocket.Lock()
	value := mapACSmartSocket[data.Mac].Value.([]*Property)
	muACSmartSocket.Unlock()

	var lastUpdate *gtime.Time
	for _, p := range value {
		if len(p.Value) > 0 {
			dataStrArrangement = append(dataStrArrangement,
				fmt.Sprintf("%v,%v", p.Flag, p.Value[len(p.Value)-1].Value))
			if p.Value[len(p.Value)-1].LastUpdateTime != nil {
				if lastUpdate == nil {
					lastUpdate = p.Value[len(p.Value)-1].LastUpdateTime
				} else if p.Value[len(p.Value)-1].LastUpdateTime.After(lastUpdate) {
					lastUpdate = p.Value[len(p.Value)-1].LastUpdateTime
				}
			}
		}
	}
	if len(dataStrArrangement) != len(value) {
		return gconv.Bytes(data.Payload), false
	}

	messageStr := "bq00,stt" + ":" + data.Channel + ":" + strings.Join(dataStrArrangement, ";") + ":" + fmt.Sprintf("%v", lastUpdate.UnixNano()) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5
	return []byte(messageStrSrc), true
}

func checkAndInitACSmartSocketDevice(mac string, channel string, value interface{}) {
	if mapACSmartSocket[mac] == nil {
		muACSmartSocket.Lock()
		mapACSmartSocket[mac] = &Device{
			Channel: channel,
			Value:   value,
		}
		muACSmartSocket.Unlock()
	}
}
