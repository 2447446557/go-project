package mqtt

import (
	"baiqingenergy.com/bqComponent/bq-mq/mqtt5"
	"context"
	"fmt"
	"github.com/eclipse/paho.golang/paho"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/text/gstr"
	"sync"
	"time"
)

func initBroker(ctx context.Context, k string) {
	v := ClientMap[k]
	cfg := &mqtt5.Config{
		ServerURL:         v.Url,
		ClientID:          v.ClientId,
		Qos:               1,
		KeepAlive:         60,
		ConnectRetryDelay: 5,
		SubTopic:          v.Topic,
	}
	if len(v.User) != 0 {
		cfg.UserName = v.User
		cfg.Password = v.Password
	}
	if k == "client1" {
		v.Client = New(ctx, cfg, fA)
	} else if k == "client2" {
		v.Client = New(ctx, cfg, fB)
	}

	v.Chan = make(chan paho.PublishReceived, 1)
}

// New init mqtt customer
func New(ctx context.Context, cfg *mqtt5.Config, f func(received paho.PublishReceived) (bool, error)) *mqtt5.Client {
	// 1 配置初始化
	c, err := mqtt5.InitConfig(ctx, cfg, f)
	if err != nil {
		glog.Error(ctx, err.Error())
		return nil
	}
	return c
}

func fA(received paho.PublishReceived) (bool, error) {
	glog.Debug(context.TODO(), "client1 receive: ", received.Client.ClientID(), " topic:  ", received.Packet.Topic, "data: ", string(received.Packet.Payload))
	// 将client1接收到的消息写入信道
	ClientMap["client2"].Chan <- received
	//if IsBrokerATopic(received.Packet.Topic) {
	//	ClientMap["client2"].Chan <- received
	//}
	return true, nil
}
func fB(received paho.PublishReceived) (bool, error) {
	glog.Debug(context.TODO(), "client2 receive: ", received.Client.ClientID(), " topic:  ", received.Packet.Topic, "data: ", string(received.Packet.Payload))
	// 将client2接收到的消息写入信道
	ClientMap["client1"].Chan <- received
	//if IsBrokerBTopic(received.Packet.Topic) {
	//	ClientMap["client1"].Chan <- received
	//}
	return true, nil
}

func dataForwarding(ctx context.Context) {
	var wg sync.WaitGroup

	// 启动goroutine，从信道接收数据
	for k, v := range ClientMap {
		wg.Add(1)
		go func(name string, client *ClientCfg) {
			glog.Debugf(ctx, "%s 接收信道数据 goroutine 启动", name)
			for {
				//从信道中读出client写入的消息发送给mqttBroker
				select {
				case value := <-client.Chan:
					err := client.Client.Pub(ctx, value.Packet.Topic, value.Packet.Payload)
					if err != nil {
						glog.Errorf(ctx, "%s 向 %v topic: %s, 发送消息失败 message %s, err: %v", name, client.Url, value.Packet.Topic, string(value.Packet.Payload), err)
					} else {
						glog.Debugf(ctx, "%s 向 %v 的topic: %s, 发送消息成功 message %s", name, client.Url, value.Packet.Topic, string(value.Packet.Payload))
					}
				default:
					time.Sleep(100 * time.Millisecond)
				}
			}
		}(k, v)
	}

	// 等待所有goroutines完成
	wg.Wait()
}

func getProjectTopic(client string) {
	clientInfo := ClientMap[client]

	newTopic := make([]string, 0)
	for _, topic := range clientInfo.Topic {
		if gstr.Contains(topic, "install") || gstr.Contains(topic, "uninstall") || gstr.Contains(topic, "control") {
			for _, project := range clientInfo.ProjectId {
				newTopic = append(newTopic, gstr.Replace(topic, "+", fmt.Sprintf("+/%v", project)))
			}
		} else if gstr.Contains(topic, "realTimeData") {
			for _, project := range clientInfo.ProjectId {
				newTopic = append(newTopic, gstr.Replace(topic, "+", project))
			}
		} else {
			newTopic = append(newTopic, topic)
		}
	}

	ClientMap[client].Topic = newTopic
}
