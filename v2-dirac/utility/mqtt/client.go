package mqtt

import (
	"context"
	"dirac/internal/dao"
	"dirac/internal/model/entity"
	"dirac/utility/message"
	"fmt"
	"strings"

	mqtt31 "baiqingenergy.com/bqComponent/bq-mq/mqtt3.1"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

func initBroker(ctx context.Context) {
	Mux.Lock()
	for _, i2 := range BrokerList {
		i2.Client = New(ctx, i2)
		if i2.Client != nil {
			i2.Open = true
		}
	}
	Mux.Unlock()
}

// New init mqtt customer
func New(ctx context.Context, conf *BrokerTemplate) *mqtt31.Client {
	sub := getSubscription(ctx)
	// 1 配置初始化
	cfg := &mqtt31.Config{
		ServerURL:         fmt.Sprintf("%v:%v", conf.Ip, conf.Port),
		ClientID:          conf.ClientID,
		Qos:               1,
		KeepAlive:         60,
		ConnectRetryDelay: 3,
		SubTopic:          sub,
		F:                 f,
	}

	c, err := mqtt31.InitConfig(ctx, cfg)
	if err != nil {
		glog.Error(ctx, err.Error())
		return nil
	}
	return c
}

func getSubscription(ctx context.Context) []string {
	var e []*entity.BrokerSubscription
	err := dao.BrokerSubscription.Ctx(ctx).Scan(&e)
	if err != nil {
		glog.Error(ctx, "failed to get broker subscription,err:%v", err)
		return []string{}
	}
	// 获取配置文件中的项目id
	config, _ := g.Cfg().Get(ctx, "project")
	projectIds := config.Strings()
	projectTopics := []string{
		"theme/device/install/+/res",
		"theme/device/uninstall/+/res",
		"theme/device/control/+/res",
	}

	sub := make([]string, 0, len(e))
	for _, subscription := range e {
		if len(projectIds) != 0 && (gstr.InArray(projectTopics, subscription.Subscription)) {
			for _, id := range projectIds {
				sub = append(sub, gstr.Replace(subscription.Subscription, "+", fmt.Sprintf("+/%v", id)))
			}
		} else {
			sub = append(sub, subscription.Subscription)
		}
	}
	return sub
}

func f(client mqtt.Client, message mqtt.Message) {
	topic := strings.Join(strings.Split(message.Topic(), "/")[:3], "/")
	glog.Debugf(context.TODO(), "topic=%v, receive=%v", message.Topic(), string(message.Payload()))
	if topic == "theme/device/register" { // 设备注册
		processDeviceRegister(message.Topic(), string(message.Payload()))
	} else if topic == "theme/device/install" { // 设备安装
		processDeviceRegister(message.Topic(), string(message.Payload()))
	} else if topic == "theme/device/control" { // 设备控制
		processDeviceControl(message.Topic(), string(message.Payload()))
	} else if topic == "theme/device/heart" {
		processDeviceHeart(message.Topic(), string(message.Payload()))
	}
}

// processDeviceHeart 心跳
func processDeviceHeart(topic string, s string) {
	topicS := strings.Split(topic, "/")
	clientID := topicS[3]
	ctx := gctx.New()

	data := gconv.Map(gconv.Bytes(s))
	glog.Debug(context.TODO(), clientID, data)

	gate, err := dao.Gateway.Get(ctx, clientID)
	if err != nil {
		return
	}

	if gate == nil {
		_ = dao.Gateway.Insert(ctx, &entity.Gateway{
			Name: gconv.String(data["name"]),
			Flag: clientID,
		})
	} else {
		_ = dao.Gateway.Update(ctx, clientID, gconv.String(data["name"]))
	}
}

// 设备控制响应
func processDeviceControl(topic string, s string) {
	topicS := strings.Split(topic, "/")
	clientID := topicS[3]

	dataS := strings.Split(s, ":")
	if len(dataS) != 4 {
		glog.Warningf(context.TODO(), "控制结果数据格式不对 topic %s, data %s", topic, s)
		return
	}
	registerId := dataS[0]
	channelId := dataS[1]
	recordId := dataS[2]
	param := strings.Split(dataS[3], ";")
	var result string
	var status int
	switch len(param) {
	case 1:
		if value := strings.Split(param[0], ","); len(value) == 2 {
			status = gconv.Int(value[1])
		}
	case 2:
		if value := strings.Split(param[0], ","); len(value) == 2 {
			status = gconv.Int(value[1])
		}
		if value := strings.Split(param[1], ","); len(value) == 2 {
			result = value[1]
		}
	default:
		return
	}

	glog.Debug(context.TODO(), "processDeviceControl: ", topic, clientID, registerId, recordId, channelId, status)
	ctx := gctx.New()
	res, err := dao.DeviceControlHistory.Get(ctx, registerId)
	if err != nil {
		return
	}
	err = dao.DeviceControlHistory.Update(ctx, registerId, channelId, status, result)
	if err != nil {
		return
	}
	command := ""
	if res != nil {
		command = res.Command
	}
	data := g.Map{
		"status":        status,
		"channel":       channelId,
		"recordId":      recordId,
		"controlTime":   gtime.Now().Format("Y-m-d H:i:s"),
		"failureReason": result,
		"command":       command,
	}
	message.DeviceControl(ctx, registerId, data)
}

func processDeviceRegister(topic string, data string) {
	topicS := strings.Split(topic, "/")
	dataS := strings.Split(data, ":")
	if len(dataS) < 4 {
		return
	}
	registerId := dataS[0]
	prjId := dataS[1]
	channelId := dataS[2]
	param := dataS[3]
	clientID := topicS[3]

	ctx := gctx.New()
	dev, err := dao.Device.GetByRegisterId(ctx, registerId, &entity.Device{
		Gateway: clientID,
		Channel: channelId,
		Param:   param,
		PrjId:   prjId,
	})
	if err != nil {
		return
	}
	if dev == nil {
		return
	}

	sp := strings.Split(dataS[4], ",")
	if len(sp) != 2 {
		return
	}
	status := gconv.Uint(sp[1])
	_ = dao.DeviceRegister.Update(ctx, &entity.DeviceRegister{
		DeviceId:   dev.Id,
		RegisterId: registerId,
		Status:     status,
	})
}
