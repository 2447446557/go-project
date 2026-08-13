package device

import (
	"encoding/json"
	"fmt"
	"messier/app/dao"
	"messier/app/iot/guard/eventBus"
	"messier/app/model"
	"messier/app/util/notify/bussiness"
	"net"
	"strings"
	"time"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
)

type RespStatus struct {
	Status  bool     `json:"status"`
	Error   error    `json:"err"`
	Alarm   []string `json:"alarm"`
	Message *RespMessage
	Time    time.Duration `json:"time"`
}

type RespMessage struct {
	CommName string
	CommType string
	CollName string
	NodeName string
	Channel  string
	Send     []byte
}

func (r *RespStatus) Check(event *eventBus.Bus) bool {
	flag := true
	if r.Status == false ||
		(r.Error != nil && len(r.Error.Error()) > 0) {
		if r.Message != nil {
			r.Message.sendNotify(r.Error.Error())
			r.Message.sendToMqtt(event, r.Error.Error())
			r.Message.addGateWayHistory(r.Error.Error())
		}
		flag = false
	}

	if len(r.Alarm) > 0 {
		for _, s := range r.Alarm {
			r.Message.sendNotify(s)
			r.Message.sendToMqtt(event, s)
			r.Message.addGateWayHistory(s)
		}
	}
	return flag
}

func (r *RespMessage) addGateWayHistory(msg string) {
	go func() {
		t := model.GuardMessageFailLog{
			CommName: r.CommName,
			CommType: r.CommType,
			CollName: r.CollName,
			NodeName: r.NodeName,
			Request:  fmt.Sprintf("%X", r.Send),
			Response: msg,
		}
		_ = dao.GuardMessageFailLog.Create(&t)
	}()
}

func (r *RespMessage) sendNotify(msg string) {
	go func() {
		bussiness.Report(r.CommName, r.CommType, r.CollName, r.NodeName, msg)
	}()
}

// sendToMqtt 数据上报到 mqtt
func (r *RespMessage) sendToMqtt(event *eventBus.Bus, msg string) {

	data := g.Map{
		"commName":  r.CommName,
		"response":  msg,
		"request":   fmt.Sprintf("%X", r.Send),
		"channel":   r.Channel,
		"nodeName":  r.NodeName,
		"collName":  r.CollName,
		"commType":  r.CommType,
		"createdAt": gtime.Now(),
	}

	var (
		ipAddr, _ = net.InterfaceAddrs()
		ip        = make([]string, 0, len(ipAddr))
	)
	for _, addr := range ipAddr {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				ip = append(ip, ipNet.IP.String())
			}
		}
	}
	data["ip"] = strings.Join(ip, ";")

	dataByte, err := json.Marshal(data)
	if err != nil {
		glog.Errorf("json marshal:%v", err)
		return
	}
	if event == nil {
		return
	}
	event.Publish("gatewayErr", CollectInterfaceEventTemplate{
		Topic:    "gatewayErr",
		CollName: r.CollName,
		NodeName: r.NodeName,
		Channel:  r.Channel,
		Time:     gtime.Now(),
		Content:  dataByte,
	})
}
