// Package mqttx MQTT 客户端统一封装（paho.golang/autopaho，MQTT v5）。
// 从 mqSttAgent5/handler、dataRecovery/mqtt 等重复实现中收敛而来，
// 统一处理：连接、断线重连、上线订阅、消息回调、优雅退出。
package mqttx

import (
	"context"
	"net/url"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/paho"
)

// Config MQTT 客户端配置。
type Config struct {
	Broker    string   // 服务器地址，如 mqtt://host:1883
	ClientID  string   // 客户端 id
	UserName  string   // 用户名（可为空）
	Password  string   // 密码（可为空）
	Topics    []string // 上线后订阅的主题
	OnMessage func(topic string, payload []byte) // 消息回调
	KeepAlive uint16  // 保活秒数（0 用默认 180）
	QoS       byte    // 订阅 QoS（默认 0）
}

// Client 连接管理器。
type Client struct {
	cm  *autopaho.ConnectionManager
	cfg Config
}

// New 创建 MQTT 客户端并等待连接就绪（带重试，由 autopaho 内部保证）。
// 返回 nil 表示配置不可用（broker 为空）或创建失败。
func New(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Broker == "" {
		return nil, nil
	}
	if cfg.KeepAlive == 0 {
		cfg.KeepAlive = 180
	}

	u, err := url.Parse(cfg.Broker)
	if err != nil {
		logx.S.Errorf("mqtt 地址解析失败: %s, err: %v", cfg.Broker, err)
		return nil, err
	}

	clicfg := autopaho.ClientConfig{
		ServerUrls:            []*url.URL{u},
		KeepAlive:             cfg.KeepAlive,
		SessionExpiryInterval: 600,
		ConnectRetryDelay:     5 * time.Second,
		ClientConfig: paho.ClientConfig{
			ClientID: cfg.ClientID,
		},
	}
	if cfg.OnMessage != nil {
		clicfg.ClientConfig.OnPublishReceived = []func(received paho.PublishReceived) (bool, error){
			func(received paho.PublishReceived) (bool, error) {
				cfg.OnMessage(received.Packet.Topic, received.Packet.Payload)
				return true, nil
			},
		}
	}
	if cfg.UserName != "" {
		clicfg.ConnectUsername = cfg.UserName
		clicfg.ConnectPassword = []byte(cfg.Password)
	}
	clicfg.OnConnectionUp = connectionUp(&cfg)
	clicfg.OnConnectError = func(err error) {
		logx.S.Errorf("mqtt 连接错误: %v", err)
	}
	clicfg.OnClientError = func(err error) {
		logx.S.Errorf("mqtt 客户端错误: %v", err)
	}
	clicfg.OnServerDisconnect = func(d *paho.Disconnect) {
		logx.S.Errorf("mqtt 服务端断开，尝试重连，reason: %v", d.ReasonCode)
	}

	cm, err := autopaho.NewConnection(ctx, clicfg)
	if err != nil {
		logx.S.Errorf("mqtt 连接创建失败: %v", err)
		return nil, err
	}
	if err = cm.AwaitConnection(ctx); err != nil {
		logx.S.Errorf("mqtt 等待连接失败: %v", err)
	}
	return &Client{cm: cm, cfg: cfg}, nil
}

func connectionUp(cfg *Config) func(*autopaho.ConnectionManager, *paho.Connack) {
	return func(manager *autopaho.ConnectionManager, _ *paho.Connack) {
		topics := cfg.Topics
		logx.S.Infof("mqtt 已连接，订阅主题: %v", topics)
		subs := make([]paho.SubscribeOptions, 0, len(topics))
		for _, topic := range topics {
			subs = append(subs, paho.SubscribeOptions{Topic: topic, QoS: cfg.QoS})
		}
		if _, err := manager.Subscribe(context.Background(), &paho.Subscribe{
			Subscriptions: subs,
		}); err != nil {
			logx.S.Errorf("mqtt 订阅失败: %v", err)
		}
	}
}

// NewWithHandler 创建客户端，消息交给 handler 处理（内部起 goroutine，避免阻塞收包循环）。
func NewWithHandler(ctx context.Context, cfg Config, handler func(topic string, payload []byte)) (*Client, error) {
	cfg.OnMessage = func(topic string, payload []byte) {
		go handler(topic, payload)
	}
	return New(ctx, cfg)
}

// Publish 发布消息。
func (c *Client) Publish(ctx context.Context, topic string, qos byte, payload []byte) error {
	_, err := c.cm.Publish(ctx, &paho.Publish{
		Topic:   topic,
		QoS:     qos,
		Payload: payload,
	})
	return err
}

// Subscribe 订阅主题。
func (c *Client) Subscribe(ctx context.Context, topic string, qos byte) error {
	_, err := c.cm.Subscribe(ctx, &paho.Subscribe{
		Subscriptions: []paho.SubscribeOptions{{Topic: topic, QoS: qos}},
	})
	return err
}

// Close 断开连接。
func (c *Client) Close(ctx context.Context) {
	if c.cm != nil {
		_ = c.cm.Disconnect(ctx)
	}
}
