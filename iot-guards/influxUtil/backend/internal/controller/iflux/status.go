package iflux

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"influxUtil/api/iflux"
	"influxUtil/internal/logic"
	"influxUtil/utility"
	"strings"
)

func GetRealTimeStatus(r *ghttp.Request) {

	var req *iflux.GetRealTimeReq

	err := r.Parse(&req)
	if err != nil {
		glog.Errorf(r.GetCtx(), "parse:%v", err)
	}

	// 1 找到所有的表
	var (
		res = &iflux.GetRealTimeRes{
			None:    make([]*utility.ChannelId, 0),
			Online:  make([]*utility.ChannelId, 0),
			Offline: make([]*utility.ChannelId, 0),
		}
		gateway = map[string]struct{}{}
	)

	for _, s := range strings.Split(req.Gateway, ",") {
		if s == "" {
			continue
		}
		gateway[s] = struct{}{}
	}

	channel := utility.GetChannel(r.GetCtx())

	for _, id := range channel {
		if len(gateway) > 0 {
			if _, ok := gateway[id.Gateway]; !ok {
				continue
			}
		}
		val, _ := gcache.Get(r.GetCtx(), fmt.Sprintf("influx_status_%v", id.Channel))
		var data *utility.ChannelId
		err := val.Scan(&data)
		if err != nil {
			glog.Errorf(r.GetCtx(), "get err:%v", err)
		}
		if data != nil {
			switch data.Status {
			case "none":
				res.None = append(res.None, data)
			case "online":
				res.Online = append(res.Online, data)
			case "offline":
				res.Offline = append(res.Offline, data)

			}
		}
	}
	r.Response.Write(res)
}

func Refresh(r *ghttp.Request) {
	utility.Do(r.GetCtx())
}

func GetGatewayList(r *ghttp.Request) {

	r.Response.Write(g.Map{"gateway": utility.GateWayList})
}

func Insert(r *ghttp.Request) {
	var req *iflux.InsertReq

	err := r.Parse(&req)
	if err != nil {
		glog.Errorf(r.GetCtx(), "parse:%v", err)
		r.Response.Write(g.Map{"code": -1})
		return
	}
	if req.Channel == "" || req.Param == nil {
		return
	}
	if req.Time == nil || req.Time.IsZero() {
		r.Response.Write(g.Map{"code": -1})
		req.Time = gtime.Now()
	}

	req.Param["time"] = req.Time
	err = logic.Insert(r.GetCtx(), req)
	if err != nil {
		r.Response.Write(g.Map{"code": -1})
		return
	}
	r.Response.Write(g.Map{"code": 200})
}

func Get(r *ghttp.Request) {
	var req *iflux.InsertReq

	err := r.Parse(&req)
	if err != nil {
		glog.Errorf(r.GetCtx(), "parse:%v", err)
		r.Response.Write(g.Map{"code": -1})
		return
	}
	glog.Debug(r.GetCtx(), req.Channel)
	r.Response.Write(g.Map{"code": 200})
}
