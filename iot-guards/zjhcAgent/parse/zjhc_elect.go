package parse

import (
	"context"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

func Process(ctx context.Context, conn *gtcp.Conn, cron string, data []byte) bool {
	switch len(data) {
	case 81:
		// 注册包
		// register(ctx, conn, cron, data)
		return false
	case 6:
		// 心跳包
		heart(ctx, conn, data, cron)
	default:
		// 主动采集数据包
		address, finish := parseCustomUpload(ctx, data)
		if finish {
			go send(ctx, address)
		}
	}
	return false
}

func parseCustomUpload(ctx context.Context, data []byte) (string, bool) {
	var final bool

	if len(data) < 14 {
		return "", final
	}

	var (
		flag    = getHexString(data[10:14])
		res     = map[string]interface{}{}
		address = getAddress(getHexString(data[1:7]))
	)
	switch flag {
	case "33323435":
		ua := data[14:16]
		ub := data[16:18]
		uc := data[18:20]
		res["ua"] = SaveTwoDecimal(2, getFloatDataBCD(ua)*0.1)
		res["ub"] = SaveTwoDecimal(2, getFloatDataBCD(ub)*0.1)
		res["uc"] = SaveTwoDecimal(2, getFloatDataBCD(uc)*0.1)
	case "33323535":
		ia := data[14:17]
		ib := data[17:20]
		ic := data[20:23]
		res["ia"] = SaveTwoDecimal(2, getFloatDataBCD(ia)*0.001)
		res["ib"] = SaveTwoDecimal(2, getFloatDataBCD(ib)*0.001)
		res["ic"] = SaveTwoDecimal(2, getFloatDataBCD(ic)*0.001)
	case "33323635":
		d := data[14:17]
		res["p"] = SaveTwoDecimal(2, getFloatDataBCD(d)*0.0001)

	case "33323935":
		d := data[14 : len(data)-2]
		res["pf"] = SaveTwoDecimal(2, getFloatDataBCD(d)*0.001)
	case "3335B335":
		d := data[14 : len(data)-2]
		res["f"] = SaveTwoDecimal(2, getFloatDataBCD(d)*0.01)
	case "33333333":
		d := data[14 : len(data)-2]
		res["ep"] = SaveTwoDecimal(2, getFloatDataBCD(d)*0.01)
		final = true
	}
	ctx = context.WithValue(ctx, "address", address)
	glog.Debug(ctx, "parse", address, res)
	update(ctx, res)
	return address, final
}

// update 默认数据更新
func update(ctx context.Context, data map[string]interface{}) {
	address := gconv.String(ctx.Value("address"))
	mu.Lock()
	p := M[address]
	mu.Unlock()
	if p == nil {
		glog.Warning(ctx, "want update,but not found address", address)
		return
	}
	for k, v := range data {
		if _, ok := p.Value[k]; ok {
			p.Value[k].Value = append(p.Value[k].Value, &ElectValue{
				Value:          v,
				LastUpdateTime: gtime.Now(),
			})
			if len(p.Value[k].Value) > 10 {
				p.Value[k].Value = p.Value[k].Value[10:]
			}
		}
	}
	glog.Debug(ctx, "update", address, data)
}
