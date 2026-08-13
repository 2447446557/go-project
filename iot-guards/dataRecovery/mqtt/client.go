package mqtt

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
)

// NewMqttClient init mqtt customer
func NewMqttClient(ctx context.Context) {
	var (
		broker *url.URL
		err    error
	)

	broker, err = newBroker(ctx)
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
func newBroker(ctx context.Context) (*url.URL, error) {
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
		},
	}

	// 如果用户名密码不为空，使用用户名密码连接
	if MqttConfigInfo.UserName != "" {
		clicfg.ConnectUsername = MqttConfigInfo.UserName
		clicfg.ConnectPassword = gconv.Bytes(MqttConfigInfo.Password)
	}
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

// Mqtt网关断开时
func onServerDisconnect(disconnect *paho.Disconnect) {
	glog.Error(context.Background(), "autopaho server disconnect want reconnect.", disconnect.ReasonCode)
}

func Send(ctx context.Context, topic string, message string) (err error) {
	if cli == nil {
		time.Sleep(3 * time.Second)
		err = gerror.New("client nil")
		return
	}
	p := &paho.Publish{
		Topic:   topic,
		QoS:     0,
		Retain:  false,
		Payload: []byte(message),
	}

	_, err = cli.Publish(ctx, p)
	if err != nil {
		glog.Errorf(ctx, "send message failed to mqtt, broker: %v, topic: %v, message: %v, err: %v", MqttConfigInfo.Broker, topic, message, err)
	} else {
		glog.Debugf(ctx, "send message success to mqtt, broker: %v, topic: %v, message: %v", MqttConfigInfo.Broker, topic, message)
	}
	return
}
