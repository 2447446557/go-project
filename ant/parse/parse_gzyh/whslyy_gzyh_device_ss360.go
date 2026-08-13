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
	mapACSS360 = map[string]*Device{}
	muACSS360  sync.Mutex
)

// NewACSS360PropertyTemplate 在这里添加你想要的属性
func NewACSS360PropertyTemplate() []*Property {
	return []*Property{
		{
			Name:  "A相电压",
			Flag:  "ua",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "B相电压",
			Flag:  "ub",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "C相电压",
			Flag:  "uc",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "A相电流",
			Flag:  "ia",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "B相电流",
			Flag:  "ib",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "C相电流",
			Flag:  "ic",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "功率",
			Flag:  "p",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "开关",
			Flag:  "st",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "电量",
			Flag:  "ep",
			Value: NewACSS360PropertyValue(),
		}, {
			Name:  "运行时长",
			Flag:  "rt_minute",
			Value: NewACSS360PropertyValue(),
		},
	}
}

func NewACSS360PropertyValue() []*PropertyValue {
	return make([]*PropertyValue, 0)
}

// getACSS360PayloadParse 解析 payload 字节流
func getACSS360PayloadParse(payload string) (map[string]interface{}, bool) {
	var (
		finish   bool
		d        map[string]interface{}
		byteData = getBytes(payload)
	)
	switch len(byteData) {
	case 21:
		d = ACSS3600x0301(byteData)
	case 85:
		d = ACSS3600x0302(byteData)
		finish = true
	}
	finish = true
	return d, finish
}

func ACSS3600x0301(data []byte) map[string]interface{} {
	res := map[string]interface{}{}
	// 电压 v
	start, end := getByteStartAndEnd(1, 1)
	d := fmt.Sprintf("%02X", data[start:end])
	res["ua"] = SaveTwoDecimal(2, float64(getDec(d))*0.1)

	start, end = getByteStartAndEnd(2, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ub"] = SaveTwoDecimal(2, float64(getDec(d))*0.1)

	start, end = getByteStartAndEnd(3, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["uc"] = SaveTwoDecimal(2, float64(getDec(d))*0.1)

	// 电流 mA
	start, end = getByteStartAndEnd(4, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ia"] = SaveTwoDecimal(2, float64(getDec(d))*0.001)

	start, end = getByteStartAndEnd(5, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ib"] = SaveTwoDecimal(2, float64(getDec(d))*0.001)

	start, end = getByteStartAndEnd(6, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ic"] = SaveTwoDecimal(2, float64(getDec(d))*0.001)

	// 功率 *10 W
	start, end = getByteStartAndEnd(7, 2)
	d = fmt.Sprintf("%02X", data[start:end])
	res["p"] = SaveTwoDecimal(2, float64(getDec(d))*0.1)

	return res
}

func ACSS3600x0302(data []byte) map[string]interface{} {
	res := map[string]interface{}{}

	start, end := getByteStartAndEnd(32, 1)
	d := fmt.Sprintf("%02X", data[start:end])
	res["st"] = float64(getDec(d))

	start, end = getByteStartAndEnd(34, 2)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ep"] = SaveTwoDecimal(2, float64(getDec(d))*0.1)

	start, end = getByteStartAndEnd(38, 2)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_minute"] = float64(getDec(d))
	return res
}

func doProcessACSS360(ctx context.Context, data *Data) ([]byte, bool) {
	checkAndInitACSS360Device(data.Mac, data.Channel, NewACSS360PropertyTemplate())
	muACSS360.Lock()
	value := mapACSS360[data.Mac].Value.([]*Property)
	muACSS360.Unlock()

	// 1 更新数据
	parse, finish := getACSS360PayloadParse(data.Payload)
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

	muACSS360.Lock()
	mapACSS360[data.Mac].Value = value
	muACSS360.Unlock()

	// 2 如果是当前最后一步，那么就组装数据并返回。
	if finish {
		return pushACSS360Data(data)
	}
	return gconv.Bytes(data.Payload), false
}

// pushACSS360Data 组装成网关能够解析的数据
func pushACSS360Data(data *Data) ([]byte, bool) {
	var dataStrArrangement []string

	muACSS360.Lock()
	value := mapACSS360[data.Mac].Value.([]*Property)
	muACSS360.Unlock()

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
	// glog.Debug(context.TODO(), "change payload", messageStr)
	return []byte(messageStrSrc), true
}

func checkAndInitACSS360Device(mac string, channel string, value interface{}) {
	if mapACSS360[mac] == nil {
		muACSS360.Lock()
		mapACSS360[mac] = &Device{
			Channel: channel,
			Value:   value,
		}
		muACSS360.Unlock()
	}
}
