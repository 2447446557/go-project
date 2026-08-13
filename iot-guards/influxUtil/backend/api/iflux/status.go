package iflux

import (
	"github.com/gogf/gf/v2/os/gtime"
	"influxUtil/utility"
)

type GetRealTimeReq struct {
	Gateway string `json:"gateway"`
}

type GetRealTimeRes struct {
	None    []*utility.ChannelId `json:"none"`
	Online  []*utility.ChannelId `json:"online"`
	Offline []*utility.ChannelId `json:"offline"`
}

type InsertReq struct {
	Channel string                 `json:"channel"`
	Time    *gtime.Time            `json:"time"`
	Param   map[string]interface{} `json:"param"`
}
