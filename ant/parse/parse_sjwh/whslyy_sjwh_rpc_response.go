package parse_sjwh

import (
	"context"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"strings"
)

// 接收到控制信号的反馈

// 如果之前有值，只更新部分值
// 如果之前没有值，只上传自己
// 时间为当前的时间
// 接收完成保存后，同时给平台反馈的信号

func RpcResponse(ctx context.Context, topic string, payload []byte) ([]byte, bool) {
	deviceId := ""
	if idx := strings.LastIndex(topic, "/"); idx >= 0 && idx < len(topic)-1 {
		deviceId = topic[idx+1:]
	}
	for _, d := range Device {
		if deviceId == d.Id {
			cData := parseControlResponse(payload)
			mu.Lock()
			device := MapReportData[deviceId]
			mu.Unlock()
			data := updateData(device, cData)
			if data != nil {
				device.Value = append(device.Value, data)
			}
			return pushSJWH(deviceId)
		}
	}
	return payload, false
}

func parseControlResponse(payload []byte) map[string]interface{} {
	data := gconv.Map(payload)
	return data
}

// 如果之前有值，只更新部分值
// 如果之前没有值，只上传自己
// 时间为当前的时间
func updateData(device *Report, data map[string]interface{}) *ReportValue {
	value := &ReportValue{}

	if len(device.Value) > 0 {
		value = device.Value[len(device.Value)-1]
	}
	if data["mqtt_reporte_interval"] != nil {
		value.Interval = gconv.Int(data["mqtt_reporte_interval"])
	} else if data["relay_sw"] != nil {
		value.St = gconv.Int(data["relay_sw"])
	} else {
		return nil
	}
	if value.Interval == 0 {
		value.Interval = DefaultInterval
	}
	value.Sc = 1
	value.DevGTime = gtime.Now()
	return value
}
