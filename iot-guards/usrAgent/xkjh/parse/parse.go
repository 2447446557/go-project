package parse

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"strings"
	"sync"
	"usrAgent/equipment"
	"usrAgent/eventBus"
	"usrAgent/mqtt/local"
	"usrAgent/xkjh/send"
	"usrAgent/xkjh/tools"
)

var (
	mu  sync.Mutex
	sub = eventBus.NewSub()
)

func Response(ctx context.Context) {
	local.EventBus.Subscribe("topic:mqtt:response", sub)

	for {
		select {
		case msg := <-sub.Out():
			data, ok := msg.(*local.Response)
			glog.Debug(ctx, "topic", data.Topic, "payload", fmt.Sprintf("%02X", data.Payload))
			if !ok {
				glog.Error(ctx, "数据转换错误", msg)
			}
			if data != nil {

				usrFlag := ""
				c := strings.Split(data.Topic, "/")
				if len(c) > 0 {
					usrFlag = c[len(c)-1]
				}
				_, ok = parse(ctx, usrFlag, data.Payload)
				if ok {
					send.Send(usrFlag)
				}
			}
		default:
		}
	}

}

func parse(ctx context.Context, usrFlag string, data []byte) (string, bool) {
	data = filterFE(data)
	var final bool

	if len(data) < 14 {
		return "", final
	}

	var (
		flag    = tools.GetHexString(data[10:14])
		res     = map[string]interface{}{}
		address = tools.GetAddress(tools.GetHexString(data[1:7]))
	)
	switch flag {
	case "33323435":
		ua := data[14:16]
		ub := data[16:18]
		uc := data[18:20]
		res["ua"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(ua)*0.1)
		res["ub"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(ub)*0.1)
		res["uc"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(uc)*0.1)
	case "33323535":
		ia := data[14:17]
		ib := data[17:20]
		ic := data[20:23]
		res["ia"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(ia)*0.001)
		res["ib"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(ib)*0.001)
		res["ic"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(ic)*0.001)
	case "33323635":
		d := data[14:17]
		res["p"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(d)*0.0001)

	case "33323935":
		d := data[14 : len(data)-2]
		res["pf"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(d)*0.001)
	case "3335B335":
		d := data[14 : len(data)-2]
		res["f"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(d)*0.01)
	case "33333333":
		d := data[14 : len(data)-2]
		res["ep"] = tools.SaveTwoDecimal(2, tools.GetFloatDataBCD(d)*0.01)
		final = true
	}
	glog.Debug(ctx, "parse", address, res)
	update(ctx, usrFlag, res)
	return address, final
}

func filterFE(data []byte) []byte {
	for i, _ := range data {
		if data[i] != 0xFE {
			return data[i:]
		}
	}
	return data
}

// update 默认数据更新
func update(ctx context.Context, userFlag string, data map[string]interface{}) {
	mu.Lock()
	var p *equipment.Equipment
	for _, e := range equipment.EqList {
		if e.UsrFlag == userFlag {
			p = e
		}
	}
	mu.Unlock()
	if p == nil {
		glog.Warning(ctx, "want update,but not found address", userFlag)
		return
	}
	for k, v := range data {
		if _, ok := p.Value[k]; ok {
			p.Value[k].Value = append(p.Value[k].Value, &equipment.ElectValue{
				Value:          v,
				LastUpdateTime: gtime.Now(),
			})
			if len(p.Value[k].Value) > 10 {
				p.Value[k].Value = p.Value[k].Value[10:]
			}
		}
	}
	glog.Debug(ctx, "update", userFlag, data)
}
