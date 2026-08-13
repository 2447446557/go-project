package parse_sjwh

import (
	"context"
	"crypto/md5"
	"fmt"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"strings"
	"sync"
)

const (
	DefaultInterval = 300
)

// 1 设备
// 2 默认没有数据就会上报超时
// 3 数据上来后，直接上传

type ReportValue struct {
	Sc       float64     `json:"sc"`                    // 通讯状态
	St       int         `json:"relay_sw"`              // 开关状态
	Rssi     float64     `json:"rssi"`                  // 信号强度
	Interval int         `json:"mqtt_reporte_interval"` // 采集间隔时间，单位秒
	DevTime  string      `json:"dev_time"`
	DevGTime *gtime.Time `json:"dev_gtime"`
}

type Report struct {
	Ctx      context.Context   `json:"ctx"`
	Channel  string            `json:"channel"`
	Chan     chan *ReportValue `json:"chan"`
	Interval int               `json:"interval"`
	Value    []*ReportValue    `json:"value"`
}

// 默认保留最近100条数据

var (
	MapReportData = map[string]*Report{}
	mu            sync.Mutex
)

// 解析正常采集数据
// 解析上报数据
// 如果超过一定的时间没有采集到，设置为超时

func Process(ctx context.Context, topic string, payload []byte) ([]byte, bool) {
	deviceId := ""
	if idx := strings.LastIndex(topic, "/"); idx >= 0 && idx < len(topic)-1 {
		deviceId = topic[idx+1:]
	}
	if MapReportData[deviceId] == nil {
		mu.Lock()
		MapReportData[deviceId] = &Report{
			Channel:  getChannel(deviceId),
			Value:    make([]*ReportValue, 0, 100),
			Interval: DefaultInterval,
		}
		mu.Unlock()
	}
	if MapReportData[deviceId].Channel == "" {
		return payload, false
	}
	if strings.Contains(topic, "cloud/sjwh/telemetry/") {
		return processDefault(deviceId, payload)
	}
	return payload, false
}

func processDefault(deviceName string, payload []byte) ([]byte, bool) {
	mu.Lock()
	device := MapReportData[deviceName]
	mu.Unlock()
	data := parse(payload)
	if data != nil {
		device.Value = append(device.Value, data)
	}
	// 解析失败（data==nil）时不组包，避免 pushSJWH 中 lastTime nil panic
	if data == nil {
		return nil, false
	}
	return pushSJWH(deviceName)
}

func getChannel(deviceId string) string {
	for _, d := range Device {
		if d.Id == deviceId {
			return d.ChannelId
		}
	}
	return "not config channel"
}

func parse(payload []byte) *ReportValue {
	var d *ReportValue
	if err := gconv.Scan(payload, &d); err != nil || d == nil {
		return nil
	}
	if len(d.DevTime) > 18 {
		d.DevGTime = gtime.New(fmt.Sprintf("%v %v", d.DevTime[:10], d.DevTime[11:18]))
	} else {
		d.DevGTime = gtime.Now()
	}
	return d
}

// pushSJWH
func pushSJWH(name string) ([]byte, bool) {
	var (
		dataStrArrangement []string
		lastTime           *gtime.Time
	)

	mu.Lock()
	p := MapReportData[name]
	mu.Unlock()

	if len(p.Value) > 0 {
		dataStrArrangement = append(dataStrArrangement,
			fmt.Sprintf("%v,%v", "st", p.Value[len(p.Value)-1].St))
		dataStrArrangement = append(dataStrArrangement,
			fmt.Sprintf("%v,%v", "rssi", p.Value[len(p.Value)-1].Rssi))
		if len(p.Value) > 1 && p.Value[len(p.Value)-1].DevGTime.Sub(p.Value[len(p.Value)-2].DevGTime).Seconds() >= 5*float64(p.Value[len(p.Value)-2].Interval) {
			dataStrArrangement = append(dataStrArrangement, fmt.Sprintf(`%v,%v`, "sc", 0))
		} else {
			dataStrArrangement = append(dataStrArrangement, fmt.Sprintf(`%v,%v`, "sc", 1))
		}
		lastTime = p.Value[len(p.Value)-1].DevGTime
	}

	if lastTime == nil {
		// 无有效数据不组包（原实现此处会 panic）
		return nil, false
	}

	messageStr := "bq00,stt" + ":" + p.Channel + ":" + strings.Join(dataStrArrangement, ";") + ":" + fmt.Sprintf("%v", lastTime.UnixNano()) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5
	return []byte(messageStrSrc), true
}
