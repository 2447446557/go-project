package server

import (
	"ant/parse/parse_gzyh"
	"ant/parse/parse_sjwh"
	"bytes"
	"fmt"
	"github.com/gogf/gf/v2/os/gctx"
	"strings"

	"ant/comqtt/v2_5_0/mqtt"
	"ant/comqtt/v2_5_0/mqtt/packets"
)

type AntHook struct {
	mqtt.HookBase
}

func (h *AntHook) ID() string {
	return "ant"
}

func (h *AntHook) Provides(b byte) bool {
	return bytes.Contains([]byte{
		mqtt.OnConnect,
		mqtt.OnDisconnect,
		mqtt.OnSubscribed,
		mqtt.OnUnsubscribed,
		mqtt.OnPublished,
		mqtt.OnPublish,
	}, []byte{b})
}

func (h *AntHook) Init(config any) error {
	h.Log.Info("initialised")
	return nil
}

// OnConnect 客户端连接事件
func (h *AntHook) OnConnect(cl *mqtt.Client, pk packets.Packet) error {
	h.Log.Info("client connected", "client", cl.ID)
	return nil
}

// OnDisconnect 客户端断开事件
func (h *AntHook) OnDisconnect(cl *mqtt.Client, err error, expire bool) {
	if err != nil {
		h.Log.Info("client disconnected", "client", cl.ID, "expire", expire, "error", err)
	} else {
		h.Log.Info("client disconnected", "client", cl.ID, "expire", expire)
	}
}

// 订阅事件
func (h *AntHook) OnSubscribed(cl *mqtt.Client, pk packets.Packet, reasonCodes []byte, counts []int) {
	h.Log.Info(fmt.Sprintf("subscribed qos=%v", reasonCodes), "client", cl.ID, "filters", pk.Filters)
}

// 取消订阅事件
func (h *AntHook) OnUnsubscribed(cl *mqtt.Client, pk packets.Packet, reasonCodes []byte, counts []int) {
	h.Log.Info("unsubscribed", "client", cl.ID, "filters", pk.Filters)
}

// 发布消息事件
// 可在此处进行数据包二次处理
func (h *AntHook) OnPublish(cl *mqtt.Client, pk packets.Packet) (packets.Packet, error) {
	h.Log.Info("received from client", "client", cl.ID, "name ", string(pk.TopicName), " payload", string(pk.Payload))
	pkx := pk
	// 定制payload
	if pk.TopicName == "theme/device/air/all" {
		finish, operate, payload := parse_gzyh.Process(gctx.New(), pk.Payload)
		if finish {
			if operate == "read" {
				pkx.Payload = payload
				pkx.TopicName = "realTimeData"
			} else {
				pkx.Payload = payload
				pkx.TopicName = "cloud/control/gzyh/response"
			}
		}
	} else if pk.TopicName == "cloud/control/sjwh" {
		data := parse_sjwh.Control(gctx.New(), pk.Payload)
		_ = S.Publish("gwCtl/cloud", []byte(fmt.Sprintf(`hx:%v:%v:%v`, data["id"], data["recordId"], data["status"])), false, 0)
	} else if strings.Contains(pk.TopicName, "cloud/sjwh/telemetry") {
		payload, finish := parse_sjwh.Process(gctx.New(), pk.TopicName, pk.Payload)
		if finish {
			pkx.TopicName = "realTimeData"
			pkx.Payload = payload
		}
	} else if strings.Contains(pk.TopicName, "cloud/sjwh/rpc/response") {
		payload, finish := parse_sjwh.RpcResponse(gctx.New(), pk.TopicName, pk.Payload)
		if finish {
			pkx.TopicName = "realTimeData"
			pkx.Payload = payload
		}
	}

	return pkx, nil
}

// 消息发布完成事件
func (h *AntHook) OnPublished(cl *mqtt.Client, pk packets.Packet) {
}
