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
	mapACLINK = map[string]*Device{}
	muACLINK  sync.Mutex
)

// NewACLINKPropertyTemplate 在这里添加你想要的属性
func NewACLINKPropertyTemplate() []*Property {
	return []*Property{
		{
			Name:  "运行状态",
			Flag:  "st",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "风速",
			Flag:  "fc",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "模式",
			Flag:  "md",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "设定温度",
			Flag:  "ste",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "锁定状态",
			Flag:  "ls",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "设定温度上限",
			Flag:  "ste_upper",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "设定温度下限",
			Flag:  "ste_lower",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "实际温度",
			Flag:  "te",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "运行模式",
			Flag:  "mode",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "累计节能风速运行时间（时）",
			Flag:  "rt_fc_auto_hour",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "累计节能风速运行时间（分）",
			Flag:  "rt_fc_auto_minute",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "累计低风速运行时间（时）",
			Flag:  "rt_fc_lower_hour",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "累计低风速运行时间（分）",
			Flag:  "rt_fc_lower_minute",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "累计中风速运行时间（时）",
			Flag:  "rt_fc_middle_hour",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "累计中风速运行时间（分）",
			Flag:  "rt_fc_middle_minute",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "累计高风速运行时间（时）",
			Flag:  "rt_fc_high_hour",
			Value: NewACLINKPropertyValue(),
		}, {
			Name:  "累计高风速运行时间（分）",
			Flag:  "rt_fc_high_minute",
			Value: NewACLINKPropertyValue(),
		},
	}
}

func NewACLINKPropertyValue() []*PropertyValue {
	return make([]*PropertyValue, 0)
}

// getACLINKPayloadParse 解析 payload 字节流
func getACLINKPayloadParse(payload string) (map[string]interface{}, bool) {
	var (
		finish   bool
		d        map[string]interface{}
		byteData = getBytes(payload)
	)

	if len(byteData) == 0 {
		return nil, false
	}
	switch byteData[1] {
	case 0x03:
		d = acLink0x03(byteData)
	case 0x04:
		d = acLink0x04(byteData)
		finish = true
	default:
		return nil, false
	}
	return d, finish
}

func acLink0x03(data []byte) map[string]interface{} {
	res := map[string]interface{}{}
	if len(data) != 63 {
		return res
	}

	// 开关|1||0关 1开
	start, end := getByteStartAndEnd(1, 1)
	d := fmt.Sprintf("%02X", data[start:end])
	res["st"] = getDec(d)

	// 风速|2|| 风机:0低速 1中速 2高速 4自动
	start, end = getByteStartAndEnd(2, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	fc := getDec(d)
	switch fc {
	case 0:
		fc = 2
	case 1:
		fc = 1
	case 2:
		fc = 0
	case 3:
	case 4:
		fc = 3
	}
	res["fc"] = fc

	// 模式|3|| 模式:0取暖 1制冷
	start, end = getByteStartAndEnd(3, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	md := getDec(d)
	switch md {
	case 0:
		md = 2
	case 1:
		md = 1
	}
	res["md"] = md

	// 恒温值|4||恒温值（设定温度）
	start, end = getByteStartAndEnd(4, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ste"] = getDec(d)

	// 按键锁定|7||0解除 1锁定
	start, end = getByteStartAndEnd(7, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ls"] = getDec(d)

	// 取暖温度上限|8||
	start, end = getByteStartAndEnd(8, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ste_upper"] = getDec(d)

	// 制冷温度下限|9||
	start, end = getByteStartAndEnd(9, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["ste_lower"] = getDec(d)

	return res
}

func acLink0x04(data []byte) map[string]interface{} {
	res := map[string]interface{}{}
	if len(data) != 39 {
		return res
	}

	// 温度|1
	start, end := getByteStartAndEnd(1, 1)
	d := fmt.Sprintf("%02X", data[start:end])
	res["te"] = getDec(d)

	// 累计节能运行时间（时）|9
	start, end = getByteStartAndEnd(9, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_fc_auto_hour"] = getDec(d)

	// 累计节能运行时间（分）|10
	start, end = getByteStartAndEnd(10, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_fc_auto_minute"] = getDec(d)

	// 运行模式|11
	start, end = getByteStartAndEnd(11, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["mode"] = getDec(d)

	// 累计低风速运行时间（时）|12
	start, end = getByteStartAndEnd(12, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_fc_lower_hour"] = getDec(d)

	// 累计低风速运行时间（分）|13
	start, end = getByteStartAndEnd(13, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_fc_lower_minute"] = getDec(d)

	// 累计中风速运行时间（时）|14
	start, end = getByteStartAndEnd(14, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_fc_middle_hour"] = getDec(d)

	// 累计中风速运行时间（分）|15
	start, end = getByteStartAndEnd(15, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_fc_middle_minute"] = getDec(d)

	// 累计高风速运行时间（时）|16
	start, end = getByteStartAndEnd(16, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_fc_high_hour"] = getDec(d)

	// 累计高风速运行时间（分）|17
	start, end = getByteStartAndEnd(17, 1)
	d = fmt.Sprintf("%02X", data[start:end])
	res["rt_fc_high_minute"] = getDec(d)
	return res
}

func getByteStartAndEnd(index, len int) (int, int) {
	return 2*index + 1, 2*index + 1 + len*2
}

func doProcessACLINK(ctx context.Context, data *Data) ([]byte, bool) {
	checkAndInitACLINKDevice(data.Mac, data.Channel, NewACLINKPropertyTemplate())
	muACLINK.Lock()
	value := mapACLINK[data.Mac].Value.([]*Property)
	muACLINK.Unlock()

	// 1 更新数据
	parse, finish := getACLINKPayloadParse(data.Payload)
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

	muACLINK.Lock()
	mapACLINK[data.Mac].Value = value
	muACLINK.Unlock()

	// 2 如果是当前最后一步，那么就组装数据并返回。
	if finish {
		return pushACLINKData(data)
	}
	return gconv.Bytes(data.Payload), false
}

// pushACLINKData 组装成网关能够解析的数据
func pushACLINKData(data *Data) ([]byte, bool) {
	var dataStrArrangement []string

	muACLINK.Lock()
	value := mapACLINK[data.Mac].Value.([]*Property)
	muACLINK.Unlock()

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

func checkAndInitACLINKDevice(mac string, channel string, value interface{}) {
	if mapACLINK[mac] == nil {
		muACLINK.Lock()
		mapACLINK[mac] = &Device{
			Channel: channel,
			Value:   value,
		}
		muACLINK.Unlock()
	}
}
