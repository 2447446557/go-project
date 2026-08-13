// Package messagex centrifuge 消息中心客户端。
// 从 mqSttAgent5/tools/message 迁移，去 gf 依赖（glog → logx，gtime → time）。
package messagex

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/centrifugal/centrifuge-go"
	"github.com/golang-jwt/jwt/v5"
)

// Config 消息中心配置（对应配置文件中 message 段）。
type Config struct {
	User   string
	Ip     string
	Secret string
}

// Client 消息中心客户端。
type Client struct {
	cfg Config
}

// New 创建消息中心客户端。
func New(cfg Config) *Client {
	return &Client{cfg: cfg}
}

// Pub 发布消息到指定主题。
func (c *Client) Pub(ctx context.Context, topic string, id interface{}, data interface{}) error {
	client := newRawClient(ctx, c.cfg)
	defer client.Close()
	_ = client.Connect()

	msg := getMessageData(topic, id, data)
	if _, err := client.Publish(ctx, topic, msg); err != nil {
		logx.S.Errorf("消息中心发布失败 topic=%v, err: %v", topic, err)
		return err
	}
	return nil
}

// newRawClient 创建 centrifuge 连接客户端。
func newRawClient(ctx context.Context, cfg Config) *centrifuge.Client {
	wsURL := "ws://" + cfg.Ip + "/connection/websocket"
	client := centrifuge.NewJsonClient(wsURL, centrifuge.Config{
		Name:  cfg.User,
		Token: getToken(ctx, cfg.User, cfg.Secret, 0),
	})
	client.OnConnecting(func(e centrifuge.ConnectingEvent) {
		logx.S.Debugf("消息中心 Connecting - %d (%s)", e.Code, e.Reason)
	})
	client.OnConnected(func(e centrifuge.ConnectedEvent) {
		logx.S.Debugf("消息中心 Connected with ID %s", e.ClientID)
	})
	client.OnDisconnected(func(e centrifuge.DisconnectedEvent) {
		logx.S.Debugf("消息中心 Disconnected: %d (%s)", e.Code, e.Reason)
	})
	client.OnError(func(e centrifuge.ErrorEvent) {
		logx.S.Debugf("消息中心 Error: %s", e.Error.Error())
	})
	return client
}

type messageData struct {
	TimeStamp    int64       `json:"timestamp"`
	MessageId    string      `json:"messageId"`
	MessageTopic string      `json:"messageTopic"`
	Data         interface{} `json:"data"`
}

func getMessageData(topic string, messageId interface{}, data interface{}) []byte {
	d := &messageData{
		TimeStamp:    time.Now().Unix(),
		MessageId:    fmt.Sprintf("%v", messageId),
		MessageTopic: topic,
		Data:         data,
	}
	msg := map[string]interface{}{
		"timestamp":    d.TimeStamp,
		"messageId":    d.MessageId,
		"messageTopic": d.MessageTopic,
		"data":         d.Data,
	}
	msg["crc"] = getCrc(d)
	b, _ := json.Marshal(msg)
	return b
}

func getCrc(data interface{}) string {
	j, _ := json.Marshal(data)
	return fmt.Sprintf("%x", md5.Sum(j))[0:6]
}

func getToken(ctx context.Context, user string, secret string, exp int64) string {
	claims := jwt.MapClaims{"sub": user}
	if exp > 0 {
		claims["exp"] = exp
	}
	t, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		logx.S.Errorf("生成消息中心 token 失败: %v", err)
		return ""
	}
	return t
}
