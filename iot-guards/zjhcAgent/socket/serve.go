package socket

import (
	"context"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/os/glog"
	"io"
	"zjhcAgent/config"
	"zjhcAgent/parse"
)

func Init(ctx context.Context) {
	InitSocketServe(ctx)
}

func InitSocketServe(ctx context.Context) {
	// 1 初始化
	parse.Init(ctx)
	// 2 开启socket服务接收数据
	s := gtcp.NewServer(config.Config.Port, func(conn *gtcp.Conn) {
		go receive(ctx, conn, config.Config.Cron)
	})
	err := s.Run()
	if err != nil {
		glog.Error(ctx, "open socket zjhcAgent server", config.Config.Cron, config.Config.Port, err)
	}
}

// receive 只负责接收数据，并转发出去
func receive(ctx context.Context, conn *gtcp.Conn, cron string) {
	for {
		data, err := conn.Recv(-1)
		if err == io.EOF {
			err = nil
		}
		if err != nil {
			glog.Errorf(ctx, "gtcp receive:%v", err)
			conn.Close()
			return
		}
		if len(data) > 0 {
			_ = parse.Process(ctx, conn, cron, data)
		}
	}
}
