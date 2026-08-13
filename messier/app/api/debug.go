package api

import (
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
	"messier/app/define"
	"messier/app/service"
)

type debug struct {
	SystemBase
}

var Debug = new(debug)

func (t debug) Control(r *ghttp.Request) {
	var data *define.ControlReq
	if err := r.Parse(&data); err != nil {
		t.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	err := service.DebugControl(data)
	if err != nil {
		t.FailJsonExit(r, err.Error())
	}

	t.SusJsonExit(r, g.Map{"msg": "ok"})
}
