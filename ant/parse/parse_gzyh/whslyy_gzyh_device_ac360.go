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
	mapAC360 = map[string]*Device{}
	muAC360  sync.Mutex
)

// NewAC360PropertyTemplate 在这里添加你想要的属性
func NewAC360PropertyTemplate() []*Property {
	return []*Property{
		{
			Name:  "实际温度",
			Flag:  "te",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "湿度",
			Flag:  "hum",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "A相电压",
			Flag:  "ua",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "B相电压",
			Flag:  "ub",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "C相电压",
			Flag:  "uc",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "A相电流",
			Flag:  "ia",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "B相电流",
			Flag:  "ib",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "C相电流",
			Flag:  "ic",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "总有功功率",
			Flag:  "p",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "总无功功率",
			Flag:  "q",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "启停状态",
			Flag:  "st",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "故障报警",
			Flag:  "alm",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "控制方式",
			Flag:  "control_mode",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "继电器开关",
			Flag:  "rly",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "总用电量",
			Flag:  "ep",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "累计用电时间",
			Flag:  "rt",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "模式选择",
			Flag:  "md",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "设定温度",
			Flag:  "ste",
			Value: NewAC360PropertyValue(),
		}, {
			Name:  "风速",
			Flag:  "fc",
			Value: NewAC360PropertyValue(),
		},
	}
}

func NewAC360PropertyValue() []*PropertyValue {
	return make([]*PropertyValue, 0)
}

// getAC360PayloadParse 解析 payload 字节流
func getAC360PayloadParse(payload string) (map[string]interface{}, bool) {
	var (
		finish   bool
		d        map[string]interface{}
		byteData = getBytes(payload)
	)
	switch len(byteData) {
	case 59:
		d = ac3600x03(byteData)
	case 119:
		d = ac3600x0302(byteData)
		finish = true
	default:
		return nil, false
	}
	return d, finish
}

func ac3600x03(data []byte) map[string]interface{} {
	res := map[string]interface{}{}
	// 室内温度 3 4 1*2+1
	d := fmt.Sprintf("%02X", data[3:5])
	res["te"] = float64(getDec(d)) / 10.0

	// 室内湿度 13 14 6*2+1
	d = fmt.Sprintf("%02X", data[13:15])
	res["hum"] = float64(getDec(d))

	// A相电压 13
	d = fmt.Sprintf("%02X", data[27:29])
	res["ua"] = float64(getDec(d) / 10)
	// B相电压 14
	d = fmt.Sprintf("%02X", data[29:31])
	res["ub"] = float64(getDec(d) / 10)

	// C相电压 15
	d = fmt.Sprintf("%02X", data[31:33])
	res["uc"] = float64(getDec(d) / 10)

	// A相电流
	d = fmt.Sprintf("%02X", data[33:35])
	res["ia"] = float64(getDec(d) / 1000)

	// B相电流
	d = fmt.Sprintf("%02X", data[35:37])
	res["ib"] = float64(getDec(d) / 1000)

	// C相电流
	d = fmt.Sprintf("%02X", data[37:39])
	res["ic"] = float64(getDec(d) / 1000)

	// 总有功功率 19-20
	d = fmt.Sprintf("%02X", data[39:43])
	res["p"] = float64(getDec(d) / 10)

	// 总无功功率 21 -22
	d = fmt.Sprintf("%02X", data[43:47])
	res["q"] = float64(getDec(d) / 10)

	// 故障报警 27
	d = fmt.Sprintf("%02X", data[55:57])
	res["alm"] = float64(getDec(d) / 10)

	return res
}

// 0x03-2 xx 03 01 2c 00
func ac3600x0302(data []byte) map[string]interface{} {
	res := map[string]interface{}{}

	// 控制方式|智控/手控|300 (0x012C)
	d := fmt.Sprintf("%02X", data[3:5])
	res["control_mode"] = getDec(d)

	// 继电器|开关|331 (0x014B)
	d = fmt.Sprintf("%02X", data[65:67])
	res["rly"] = getDec(d)

	// 电量|总已用电量|333-334   (0x14D-0x014E)
	d = fmt.Sprintf("%02X", data[69:73])
	res["ep"] = float64(getDec(d)) / 10

	// 电量|累计用电时间|337-338 (0x0151-0x0152)
	d = fmt.Sprintf("%02X", data[77:81])
	res["rt"] = getDec(d)

	// 353 0 开 1 关
	d = fmt.Sprintf("%02X", data[109:111])
	st := getDec(d)
	switch st {
	case 1:
		res["st"] = 0
	case 0:
		res["st"] = 1
	}

	// 354 //0自动  1制冷  2除湿  3送风  4制热  其他 关机
	d = fmt.Sprintf("%02X", data[111:113])
	md := getDec(d)
	switch md {
	case 0: // 自动
		md = 4
	case 1: // 制冷
		md = 0
	case 2: // 除湿
		md = 2
	case 3: // 送风
		md = 3
	case 4: // 制热
		md = 1
	}
	res["md"] = md

	// 355 0=16度  1=17度  2=18度....以此类推 14=30度
	d = fmt.Sprintf("%02X", data[113:115])
	res["ste"] = getDec(d) + 16

	// 356 0自动风速  1一格  2两格  3三格
	d = fmt.Sprintf("%02X", data[115:117])
	res["fc"] = getDec(d)

	return res
}

func doProcessAC360(ctx context.Context, data *Data) ([]byte, bool) {
	checkAndInitAC360Device(data.Mac, data.Channel, NewAC360PropertyTemplate())
	muAC360.Lock()
	value := mapAC360[data.Mac].Value.([]*Property)
	muAC360.Unlock()

	// 1 更新数据
	parse, finish := getAC360PayloadParse(data.Payload)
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

	muAC360.Lock()
	mapAC360[data.Mac].Value = value
	muAC360.Unlock()

	// 2 如果是当前最后一步，那么就组装数据并返回。
	if finish {
		return pushAC360Data(data)
	}
	return gconv.Bytes(data.Payload), false
}

// pushAC360Data 组装成网关能够解析的数据
func pushAC360Data(data *Data) ([]byte, bool) {
	var dataStrArrangement []string

	muAC360.Lock()
	value := mapAC360[data.Mac].Value.([]*Property)
	muAC360.Unlock()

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
	if len(dataStrArrangement) != len(value) || lastUpdate == nil {
		return gconv.Bytes(data.Payload), false
	}

	messageStr := "bq00,stt" + ":" + data.Channel + ":" + strings.Join(dataStrArrangement, ";") + ":" + fmt.Sprintf("%v", lastUpdate.UnixNano()) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5
	return []byte(messageStrSrc), true
}

func checkAndInitAC360Device(mac string, channel string, value interface{}) {
	if mapAC360[mac] == nil {
		muAC360.Lock()
		mapAC360[mac] = &Device{
			Channel: channel,
			Value:   value,
		}
		muAC360.Unlock()
	}
}
