package message

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"messier/app/iot/setting"
	"messier/app/service"
	"messier/app/util/remote"

	"github.com/centrifugal/centrifuge-go"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
	"github.com/golang-jwt/jwt/v4"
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

var (
	ApiKey    = g.Cfg().GetString("center.apiKey")
	ApiSecret = g.Cfg().GetString("center.apiSecret")
	URI       = g.Cfg().GetString("center.uri")
	ClientId  = g.Cfg().GetString("gw.clientId")
	User      = g.Cfg().GetString("message.user")
	Ip        = g.Cfg().GetString("message.ip")
	Secret    = g.Cfg().GetString("message.secret")
)

const ApiTestData = "/ossp-center/api/deviceDocking/receiveDataTestResult"

func initCfg(ctx context.Context) (*Config, error) {
	let := g.Cfg().Get("message")
	if let == nil {
		return nil, errors.New("数据库未配置消息中心")
	}
	var data = &Config{
		User:   User,
		Ip:     Ip,
		Secret: Secret,
	}
	return data, nil
}

func Init(ctx context.Context) {
	initTopic(ctx)
	Sub(ctx)
}

func Pub(ctx context.Context, topic string, id interface{}, data interface{}) error {
	cfg, err := initCfg(ctx)
	if err != nil {
		return err
	}
	client := newClient(ctx, cfg)
	defer client.Close()
	_ = client.Connect()

	data = getMessageData(topic, id, data)
	publish, err := client.Publish(ctx, topic, gconv.Bytes(data))
	if err != nil {
		glog.Error(ctx, "err", err)
		return err
	}
	glog.Debug(ctx, publish, err)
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
	glog.Debug(context.TODO(), d1)
	d1["crc"] = crc
	return d1
}

func getCrc(data interface{}) string {
	j, _ := json.Marshal(data)
	glog.Debug(context.TODO(), string(j), fmt.Sprintf("%x", md5.Sum(j)))
	return fmt.Sprintf("%x", md5.Sum(j))[0:6]
}

func Sub(ctx context.Context) {
	cfg, err := initCfg(ctx)
	if err != nil {
		return
	}
	c := newClient(ctx, cfg)
	subPluginInstall(ctx, c)
	subNetwork(ctx, c)
	subDataTest(ctx, c)
}

// 接消息更新网关信息
func subNetwork(ctx context.Context, c *centrifuge.Client) {
	subscription, err := c.NewSubscription(NetworkTopic, centrifuge.SubscriptionConfig{
		Recoverable: true,
		JoinLeave:   true,
	})
	if err != nil {
		return
	}
	err = c.Connect()
	if err != nil {
		glog.Error("err", err)
	}
	subscription.OnPublication(func(event centrifuge.PublicationEvent) {
		var data *SubData
		err = gconv.Scan(event.Data, &data)
		if err != nil {
			glog.Error("结构体解析错误")
		}
		switch data.MessageTopic {
		case NetworkTopic:
			netData := setting.NetworkConfigParamTemplate{
				Name:          "eth0",
				ConfigEnable:  true,
				DHCPEnable:    false,
				ConfigIP:      gconv.String(data.Data["ip"]),
				ConfigNetmask: gconv.String(data.Data["mask"]),
				ConfigGateway: gconv.String(data.Data["gateway"]),
				ProjectIp:     gconv.String(data.Data["projectId"]),
				ProjectPort:   gconv.String(data.Data["projectPort"]),
			}
			err = service.SysNetwork.ModifyNetworkConfigParam(netData)
			if err != nil {
				glog.Error("err:", err)
			}
		default:
		}
	})
	_ = subscription.Subscribe()
}

func subDataTest(ctx context.Context, c *centrifuge.Client) {
	subscription, err := c.NewSubscription(DataTestTopic, centrifuge.SubscriptionConfig{
		Recoverable: true,
		JoinLeave:   true,
	})
	if err != nil {
		return
	}
	err = c.Connect()
	if err != nil {
		glog.Error("err", err)
	}
	subscription.OnPublication(func(event centrifuge.PublicationEvent) {
		var data *SubData
		err = gconv.Scan(event.Data, &data)
		if err != nil {
			glog.Error("结构体解析错误")
		}
		glog.Debug("messageData", data)
		switch data.MessageTopic {
		case DataTestTopic:
			// 查找对应脚本进行一次采集
			resData := g.Map{
				"collectResult": "",
				"message":       "",
				"messageId":     data.MessageId,
				"status":        0,
			}
			collectRes, err := CollectionDeal(data)
			resData["message"] = collectRes["message"]
			if err != nil {
				resData["status"] = 1
				glog.Error("err:", err)
			} else {
				resData["collectResult"] = collectRes["rxStr"]
			}
			glog.Debug("res:", resData)
			// 采集结果通过api回传
			header := g.Map{
				"apiKey":       ApiKey,
				"apiSecret":    ApiSecret,
				"Content-Type": "application/json",
			}
			_, err = remote.HTTPPost(URI+ApiTestData, resData, header)
			if err != nil {
				glog.Error("采集结果通过api回传错误:", err)
			}
		default:
		}
	})
	_ = subscription.Subscribe()
}

func subPluginInstall(ctx context.Context, c *centrifuge.Client) {
	subscription, err := c.NewSubscription(PluginInstallTopic, centrifuge.SubscriptionConfig{
		Recoverable: true,
		JoinLeave:   true,
	})
	if err != nil {
		return
	}
	err = c.Connect()
	if err != nil {
		glog.Error("err", err)
	}
	subscription.OnPublication(func(event centrifuge.PublicationEvent) {
		var data *SubData
		err = gconv.Scan(event.Data, &data)
		if err != nil {
			glog.Error("结构体解析错误")
		}
		glog.Debug("messageData", data)
		switch data.MessageTopic {
		case PluginInstallTopic:
			// 根据路径进行安装包下载安装
			err = PluginInstall(ctx, data.MessageId, data.Data)
			if err != nil {
				glog.Error("插件安装失败：", err)
			}
		default:
		}
	})
	_ = subscription.Subscribe()
}

func getToken(ctx context.Context, user string, secret string, exp int64) string {
	claims := jwt.MapClaims{"sub": user}
	if exp > 0 {
		claims["exp"] = exp
	}
	t, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		glog.Errorf("generate token:%v", err)
		return ""
	}
	return t
}
