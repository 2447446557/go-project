package message

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/centrifugal/centrifuge-go"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/golang-jwt/jwt/v4"
	"os"
)

type Config struct {
	User   string `yaml:"user"`
	Ip     string `yaml:"ip"`
	Secret string `yaml:"secret"`
}

type SubData struct {
	Timestamp    int64                  `json:"timestamp"`
	Crc          string                 `json:"crc"`
	MessageId    string                 `json:"messageId"`
	MessageTopic string                 `json:"messageTopic"`
	Data         map[string]interface{} `json:"data"`
}

var Client *centrifuge.Client

func initCfg(ctx context.Context) (*Config, error) {
	let, err := g.Cfg().Get(ctx, "message")
	if err != nil {
		return nil, err
	}
	if let == nil {
		return nil, errors.New("数据库未配置消息中心")
	}
	var data *Config
	let.Scan(&data)
	return data, nil
}

func Init(ctx context.Context) {
	initTopic(ctx)
	cfg, err := initCfg(ctx)
	if err != nil {
		return
	}
	newClient(ctx, cfg)
}

func Pub(ctx context.Context, topic string, id interface{}, data interface{}) error {
	data = getMessageData(topic, id, data)
	_, err := Client.Publish(gctx.New(), topic, gconv.Bytes(data))
	if err != nil {
		glog.Error(ctx, "err", err)
		return err
	}
	return nil
}

func PubWithClient(ctx context.Context, client *centrifuge.Client, topic string, id interface{}, data interface{}) error {
	data = getMessageData(topic, id, data)
	_, err := client.Publish(ctx, topic, gconv.Bytes(data))
	if err != nil {
		glog.Error(ctx, "err", err)
		return err
	}
	return nil
}

func getMessageData(topic string, messageId interface{}, data interface{}) interface{} {
	type D struct {
		TimeStamp    int64       `json:"timestamp"`
		MessageId    string      `json:"messageId"`
		MessageTopic string      `json:"messageTopic"`
		Data         interface{} `json:"data"`
	}
	d := &D{
		TimeStamp:    gtime.Now().Unix(),
		MessageId:    gconv.String(messageId),
		MessageTopic: topic,
		Data:         data,
	}
	crc := getCrc(d)
	d1 := gconv.Map(d)
	d1["crc"] = crc
	esc := json.NewEncoder(os.Stdout)
	esc.SetEscapeHTML(false)
	_ = esc.Encode(d1)
	return d1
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
		glog.Errorf(ctx, "generate token:%v", err)
		return ""
	}
	return t
}
