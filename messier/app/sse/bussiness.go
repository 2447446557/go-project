package sse

import (
	"messier/app/service"

	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
)

func newMonitorServer(c *client) {
	ticker := NewTicker(c.Interval)
	for {
		ret, err := service.SysNetwork.GetHostInfo()
		es := *c.E
		if err != nil {
			es.SendEventMessage(err.Error(), EventError, gconv.String(gtime.Now().Unix()))
		} else {
			data := sData{
				Topic: "status",
				Data:  ret,
			}
			es.SendEventMessage(gconv.String(data), EventMessage, gconv.String(gtime.Now().Unix()))
		}
		if c.NotFoundAnyCustomers() {
			c.close()
			return
		}
		<-ticker.C
	}

}
