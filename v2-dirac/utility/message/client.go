package message

import (
	"context"
	"fmt"
	"github.com/centrifugal/centrifuge-go"
	"github.com/gogf/gf/v2/os/glog"
	"time"
)

func newClient(ctx context.Context, cfg *Config) {
	wsURL := "ws://" + cfg.Ip + "/connection/websocket"
	client := centrifuge.NewJsonClient(wsURL, centrifuge.Config{
		Name:  cfg.User,
		Token: getToken(ctx, cfg.User, cfg.Secret, 0),
	})
	client.OnConnecting(func(e centrifuge.ConnectingEvent) {
		glog.Debugf(ctx, "Connecting - %d (%s)", e.Code, e.Reason)
	})
	client.OnConnected(func(e centrifuge.ConnectedEvent) {
		glog.Debugf(ctx, "Connected with ID %s", e.ClientID)
	})
	client.OnDisconnected(func(e centrifuge.DisconnectedEvent) {
		glog.Debugf(ctx, "Disconnected: %d (%s)", e.Code, e.Reason)
		// 断开重连
		reconnect(client)
	})

	client.OnError(func(e centrifuge.ErrorEvent) {
		glog.Debugf(ctx, "Error: %s", e.Error.Error())
	})

	client.OnMessage(func(e centrifuge.MessageEvent) {
		glog.Debugf(ctx, "Message from server: %s", string(e.Data))
	})

	client.OnSubscribed(func(e centrifuge.ServerSubscribedEvent) {
		glog.Debugf(ctx, "Subscribed to server-side channel %s: (was recovering: %v, recovered: %v)", e.Channel, e.WasRecovering, e.Recovered)
	})
	client.OnSubscribing(func(e centrifuge.ServerSubscribingEvent) {
		glog.Debugf(ctx, "Subscribing to server-side channel %s", e.Channel)
	})
	client.OnUnsubscribed(func(e centrifuge.ServerUnsubscribedEvent) {
		glog.Debugf(ctx, "Unsubscribed from server-side channel %s", e.Channel)
	})

	client.OnPublication(func(e centrifuge.ServerPublicationEvent) {
		glog.Debugf(ctx, "Publication from server-side channel %s: %s (offset %d)", e.Channel, e.Data, e.Offset)
	})
	client.OnJoin(func(e centrifuge.ServerJoinEvent) {
		glog.Debugf(ctx, "Join to server-side channel %s: %s (%s)", e.Channel, e.User, e.Client)
	})
	client.OnLeave(func(e centrifuge.ServerLeaveEvent) {
		glog.Debugf(ctx, "Leave from server-side channel %s: %s (%s)", e.Channel, e.User, e.Client)
	})
	client.Connect()
	Client = client
}

func reconnect(client *centrifuge.Client) {
	for {
		// 这里可以添加重连前的延迟
		time.Sleep(2 * time.Second)

		// 尝试重新连接
		if err := client.Connect(); err != nil {
			fmt.Printf("Reconnection failed: %v\n", err)
		} else {
			fmt.Println("Reconnected success!")
			break // 重连成功，退出重连循环
		}
	}
}
