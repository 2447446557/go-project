package iot

import (
	"context"
	"dataFaker/equipment"
	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/v2/frame/g"
)

type Req struct {
	g.Meta  `path:"/iot" method:"get"`
	Channel string `v:"required" dc:"channel id"` //channel参数，必填
}
type Res map[string]interface{}

type Iot struct {
}

// Process 根据请求的channel返回对应的模拟数据
// 1 预处理
// 2 解析 influx 查询语句
// 3 根据解析生成模拟数据
// 4 返回
func (i *Iot) Process(ctx context.Context, req *Req) (Res, error) {
	log.Debug(ctx, `receive say: `, req)
	return equipment.FakeValue(req.Channel)
}
