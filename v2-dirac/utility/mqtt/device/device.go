package device

import (
	"context"
	"dirac/utility/format"
	"dirac/utility/mqtt"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"strings"
)

// 云端设备相关操作

// Register 设备的注册
// Topic  theme/device/register/{gateway}/req
func Register(gateway string, param []byte) {
	if len(gateway) == 0 {
		return
	}
	client := getClientByManufacturer(gateway)
	if client != nil && client.Open && client.Client != nil {
		topic := "theme/device/register/" + gateway + "/req"
		err := client.Client.Pub(topic, param)
		glog.Debug(context.TODO(), "send", topic, client.Ip, string(param), err)
	}
}

// Install 设备的安装
// Topic  theme/device/install/{gateway}/req
func Install(gateway string, param []byte) {
	if len(gateway) == 0 {
		return
	}
	client := getClientByManufacturer(gateway)
	if client != nil && client.Open && client.Client != nil {
		topic := "theme/device/install/" + gateway + "/req"
		err := client.Client.Pub(topic, param)
		glog.Debug(context.TODO(), "send", topic, client.Ip, string(param), err)
	}
}

// Uninstall 设备的删除
// Topic  theme/device/uninstall/{gateway}/req
func Uninstall(gateway string, param []byte) {
	if len(gateway) == 0 {
		return
	}
	client := getClientByManufacturer(gateway)
	if client != nil && client.Open && client.Client != nil {
		topic := "theme/device/uninstall/" + gateway + "/req"
		err := client.Client.Pub(topic, param)
		glog.Debug(context.TODO(), "send", topic, client.Ip, string(param), err)
	}
}

func getClientByManufacturer(gateway string) *mqtt.BrokerTemplate {
	mqtt.Mux.Lock()
	defer mqtt.Mux.Unlock()
	for _, template := range mqtt.BrokerList {
		for _, m := range template.Gateways {
			if strings.Contains(gateway, m.Flag) {
				return template
			}
		}
	}
	return nil
}

func Control(messageId string, gateway string, channel string, recordId string, cmd string, value string) {
	client := getClientByManufacturer(gateway)
	if client != nil && client.Open && client.Client != nil {
		topic := fmt.Sprintf("theme/device/control/%v/req", gateway)
		p := fmt.Sprintf("%v:%v:%v:%v:%v:", messageId, channel, recordId, cmd, value)
		md5 := format.GetMd5(p)
		err := client.Client.Pub(topic, []byte(p+md5))

		glog.Debug(context.TODO(), "send", topic, client.Ip, p+md5, err)
	} else {
		glog.Debug(context.TODO(), "control send client err", gateway, client)
	}
}

// UpdateFrequency 修改频率 theme/device/frequency/{mqttClientID}/req
// interval 时间间隔 单位分钟  消息ID:项目ID:channelId:x:md5校验位
func UpdateFrequency(gateway string, param []byte) {
	if len(gateway) == 0 {
		return
	}
	client := getClientByManufacturer(gateway)
	if client != nil && client.Open && client.Client != nil {
		topic := "theme/device/frequency/" + gateway + "/req"
		err := client.Client.Pub(topic, param)
		glog.Debug(context.TODO(), "send", topic, client.Ip, string(param), err)
	}
}
