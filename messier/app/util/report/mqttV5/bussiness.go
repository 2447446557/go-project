package mqttV5

import (
	"fmt"
	"github.com/gogf/gf/os/glog"
	"messier/app/iot/guard/device"
	"messier/app/util/common"
	"messier/app/util/communication"
	"messier/app/util/lost_data"
	"strings"
	"time"

	"github.com/gogf/gf/os/gctx"
	"github.com/gogf/gf/util/gconv"
)

var controlData = make(chan string, 0)
var diracControlData = make(chan string, 0)
var diracControlTopic string

func GetControl() {
	for {
		select {
		case msg := <-controlData:
			// 1 解析成结构体
			data := parse(msg)
			for _, template := range device.CollectInterfaceMap.Coll {
				template.ControlProcess(data)
			}
		case msg := <-diracControlData:
			data := parseDiracControl(msg)
			go func(data *common.Control) {
				channelExit := false
			outer:
				for _, template := range device.CollectInterfaceMap.Coll {
					for _, nodeTemplate := range template.DeviceNodeMap {
						if nodeTemplate.ChannelId == data.ChannelId {
							channelExit = true
							ok := false
							var result string
							// 若控制失败重试，最多3次
							for i := 0; i < 3; i++ {
								result, ok = template.ControlProcess(data)
								if ok {
									glog.Debug("diracControl success: ", data)
									break
								}
								time.Sleep(100 * time.Millisecond)
							}
							sendDiracControlResponse(data.Version, data.ChannelId, data.RecordId, ok, result)
							break outer
						}
					}
				}
				if !channelExit {
					// 没有找到channel
					sendDiracControlResponse(data.Version, data.ChannelId, data.RecordId, false, "设备在网关上不存在")
				}
			}(data)

		default:
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func sendDiracControlResponse(version string, channelId string, recordId string, ok bool, result string) {
	projectId := communication.Project.Projectid
	topic := diracControlTopic[:strings.LastIndex(diracControlTopic, "/")] + "/" + projectId + "/res"
	status := 1
	if !ok {
		status = 2
	}
	data := fmt.Sprintf("%v:%v:%v:status,%v;failureReason,%s", version, channelId, recordId, status, result)
	for _, gw := range ReportServiceGWList {
		if gw.Status == 1 && gw.Enable && gw.Client != nil {
			err := gw.Client.Pub(gctx.New(), topic, []byte(data))
			if err != nil {
				lost_data.DataLost(gctx.New(), topic, data)
				glog.Errorf("send message topic=%s, data=%s failed", topic, data)
				continue
			}
		} else {
			lost_data.DataLost(gctx.New(), topic, data)
		}
	}
}

// 网关标志,版本号:序号;用户id,系统号:channelId:参数key,参数value;参数key,参数value:校验码
func parse(msg string) *common.Control {
	value := strings.Split(msg, ":")
	if len(value) != 6 {
		return nil
	}

	res := &common.Control{}

	s := strings.Split(value[0], ",")
	if len(s) == 2 {
		res.GateWayFlag = s[0]
		res.Version = s[1]
	}

	res.Step = gconv.Int(value[1])

	s = strings.Split(value[2], ",")
	if len(s) == 2 {
		res.UserId = gconv.Uint(s[0])
		res.System = s[1]
	}

	res.ChannelId = value[3]

	s = strings.Split(value[4], ";")

	for _, s2 := range s {
		v := strings.Split(s2, ",")
		if len(v) == 2 {
			res.Param = append(res.Param, &common.Param{
				Command: v[0],
				Value:   v[1],
			})
		}
	}
	return res
}

// parseDiracControl 消息ID:channelID:recordId:command:value:校验位
func parseDiracControl(msg string) *common.Control {
	res := &common.Control{}
	data := strings.Split(msg, ":")
	if len(data) != 6 {
		return res
	}
	res.Version = data[0]
	res.ChannelId = data[1]
	res.RecordId = data[2]
	res.Param = []*common.Param{
		{
			Command: data[3],
			Value:   data[4],
		},
	}
	return res
}
