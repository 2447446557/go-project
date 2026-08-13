package cmd

import (
	"ant/config"
	"ant/parse/parse_sjwh"
	"ant/server"
	"context"

	"github.com/gogf/gf/v2/os/gcmd"
	log "github.com/gogf/gf/v2/os/glog"
)

var (
	confFile string
)
var serveCmd = &gcmd.Command{
	Name:  "serve",
	Brief: "start ant service",
	Arguments: []gcmd.Argument{gcmd.Argument{
		Name: "conf",
		// Options:     []gcmd.Option{{Name: "desc", Value: "desc"}
	}},
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		log.Info(context.TODO(), AppName, Version, CommitID, "@", BuiltTime)
		log.Info(context.TODO(), "powered by Baiqing Energy")
		args := parser.GetOptAll()
		if len(args) > 1 {
			// fmt.Println(cmd.Help())
			return
		}
		confFile = args["conf"]
		// 初始化
		err = config.Init(ctx, confFile)
		if err != nil {
			return err
		}
		// 开启什锦文化服务
		go parse_sjwh.Init(ctx)
		//处理逻辑
		server.StartUp(ctx)

		return
	},
}

func initMqttServe() {
	rootCmd.AddCommand(serveCmd)
}
