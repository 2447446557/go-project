package main

import (
	"github.com/gogf/gf/v2/os/gctx"
	"zjhcAgent/config"
	"zjhcAgent/mqtt"
	"zjhcAgent/socket"
)

// 浙江弘倡服务
// 读和取需要同步执行
// 如果超过三倍的时间，直接选择放弃

// 启动 socket 服务
// 监听收到的客户端并且接收数据
// 数据接收后，进行数据解析
// 数据解析完成后，借助mqttAgent数据上传
// 另外需要一个服务来监控他们
// 当两次没有上报的时候，主动结束并踢掉，结束conn

func main() {
	ctx := gctx.New()
	config.Init(ctx)
	mqtt.Init(ctx)
	socket.Init(ctx)
}
