package message

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/golang-jwt/jwt"
	"github.com/rs/xid"
	"mqSttAgent5/tools/redis"
)

var (
	ctx = context.Background()

	DataEnable, _   = g.Cfg().Get(ctx, "message.dataEnable")
	StatusEnable, _ = g.Cfg().Get(ctx, "message.statusEnable")
	User, _         = g.Cfg().Get(ctx, "message.user")
	Ip, _           = g.Cfg().Get(ctx, "message.ip")
	Secret, _       = g.Cfg().Get(ctx, "message.secret")
)

type Config struct {
	User   string `yaml:"user"`
	Ip     string `yaml:"ip"`
	Secret string `yaml:"secret"`
}

func InitCfg(ctx context.Context) (*Config, error) {
	let, _ := g.Cfg().Get(ctx, "message")
	if let == nil {
		return nil, gerror.New("数据库未配置消息中心")
	}
	var data = &Config{
		User:   User.String(),
		Ip:     Ip.String(),
		Secret: Secret.String(),
	}
	return data, nil
}

func Init(ctx context.Context) {
	initTopic(ctx)
}

func Pub(ctx context.Context, topic string, id interface{}, data interface{}) error {
	cfg, err := InitCfg(ctx)
	if err != nil {
		glog.Error(ctx, "err", err)
		return err
	}
	client := NewClient(ctx, cfg)
	defer client.Close()
	_ = client.Connect()

	data = getMessageData(topic, id, data)
	publish, err := client.Publish(ctx, topic, gconv.Bytes(data))
	if err != nil {
		glog.Error(ctx, "err", err)
		return err
	}
	glog.Debug(ctx, "pub:", publish, data, err)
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
	//glog.Debug(context.TODO(), "d1:", d1)
	d1["crc"] = crc
	return d1
}

func getCrc(data interface{}) string {
	j, _ := json.Marshal(data)
	//glog.Debug(context.TODO(), "Crc:", string(j), fmt.Sprintf("%x", md5.Sum(j)))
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

func StatusMessageSend(ctx context.Context, dataMap map[string]interface{}) bool {
	data := gconv.Map(dataMap["data"])
	status := make(map[string]string)
	for k, v := range data {
		if k == "st" || k == "sc" || k == "sf" {
			status[k] = gconv.String(v)
		}
	}
	// 数据状态变化时发送数据
	for k, v := range status {
		before, isChange := redis.CompareStatus(ctx, gconv.String(dataMap["channel"]), k, v)
		if isChange == false {
			continue
		}
		dataMap["beforeData"] = before
		topic := fmt.Sprintf("bq:%v:%v", dataMap["projectId"], ChangeTopic[k])
		err := Pub(ctx, topic, xid.New(), dataMap)
		if err != nil {
			glog.Errorf(ctx, "发送 %v 状态变更消息失败 topic:%v, message:%v", k, topic, dataMap)
			return false
		}
		glog.Infof(ctx, "发送 %v 状态变更消息 topic=%v, message:%v", k, topic, dataMap)
	}

	return true
}
