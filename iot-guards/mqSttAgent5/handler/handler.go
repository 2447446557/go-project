package handler

import (
	"context"
	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/paho"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"net/url"
	"time"
)

var (
	cli *autopaho.ConnectionManager
	ctx = context.Background()
)

type MqttClint struct {
}

// NewMqttClient init mqtt customer
func NewMqttClient(ctx context.Context) {
	//未启用mqtt功能
	if MqttConfigInfo.IsDisableMqtt() {
		glog.Debug(ctx, "mqtt function not config")
		return
	}

	var (
		broker *url.URL
		err    error
	)

	broker, err = newBroker()
	if err != nil {
		glog.Error(ctx, "err", broker)
		return
	}

	cli = newClient(ctx, broker)
	if err != nil {
		return
	}
	return
}

// TCP连接
func newBroker() (*url.URL, error) {
	u, err := url.Parse(MqttConfigInfo.Broker)
	if err != nil {
		glog.Error(ctx, "init url failed,url:", MqttConfigInfo.Broker, "err:", err)
		return nil, gerror.New("mqtt地址配置错误")
	}
	return u, nil
}

func newClient(ctx context.Context, broker *url.URL) *autopaho.ConnectionManager {
	clientId := MqttConfigInfo.ClientID
	clicfg := autopaho.ClientConfig{
		ServerUrls:            []*url.URL{broker},
		KeepAlive:             180,
		SessionExpiryInterval: 600,
		ConnectRetryDelay:     5 * time.Second,
		ClientConfig: paho.ClientConfig{
			ClientID: clientId,
			OnPublishReceived: []func(received paho.PublishReceived) (bool, error){
				f,
			},
		},
	}

	// 如果用户名密码不为空，使用用户名密码连接
	if MqttConfigInfo.UserName != "" {
		clicfg.ConnectUsername = MqttConfigInfo.UserName
		clicfg.ConnectPassword = gconv.Bytes(MqttConfigInfo.Password)
	}
	clicfg.OnConnectionUp = connectionUp(ctx)
	clicfg.OnConnectError = func(err error) {
		glog.Errorf(ctx, "autopaho mqtt connect,err:%v", err)
	}

	clicfg.OnClientError = func(err error) {
		glog.Errorf(ctx, "autopaho mqtt client,err:%v", err)
	}

	clicfg.OnServerDisconnect = onServerDisconnect

	c, err := autopaho.NewConnection(ctx, clicfg)
	if err != nil {
		glog.Errorf(ctx, "connect mqtt failed,err:%v", err)
	}

	if err = c.AwaitConnection(ctx); err != nil {
		glog.Errorf(ctx, "connect mqtt await connection failed,err:%v", err)
	}
	return c
}

func connectionUp(ctx context.Context) func(*autopaho.ConnectionManager, *paho.Connack) {
	return func(manager *autopaho.ConnectionManager, connack *paho.Connack) {
		topics := MqttConfigInfo.DataTopic
		glog.Info(ctx, "mqtt init topic", topics)
		subscriptions := make([]paho.SubscribeOptions, 0, len(topics))
		for _, topic := range topics {
			subscriptions = append(subscriptions, paho.SubscribeOptions{
				Topic: topic,
				QoS:   0,
			})
		}
		// 订阅
		if _, err := manager.Subscribe(ctx, &paho.Subscribe{
			Subscriptions: subscriptions,
		}); err != nil {
			glog.Errorf(ctx, "mqtt autopaho on connection up:%v", err)
		}
	}
}

// Mqtt网关断开时
func onServerDisconnect(disconnect *paho.Disconnect) {
	glog.Error(ctx, "autopaho server disconnect want reconnect.", disconnect.ReasonCode)
}

// 业务逻辑
func f(received paho.PublishReceived) (bool, error) {
	glog.Debug(ctx, "client", received.Client.ClientID(), " receive ", received.Packet.Topic, "data", string(received.Packet.Payload))
	go dataProcess(ctx, received)
	return true, nil
}
