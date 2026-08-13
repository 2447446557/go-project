package main

import (
	"github.com/gogf/gf/frame/g"

	log "github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/os/gcfg"
)

var (
	channel = g.Config().GetString("pid.cvChannel")
)

func main() {

	//日志设置
	log.Info("RPG start...")
	log.SetFlags(log.F_TIME_DATE | log.F_TIME_MILLI | log.F_FILE_SHORT)
	logLevel := gcfg.Instance().GetString("log")
	err := log.SetLevelStr(logLevel)
	if err != nil {
		return
	}
	//启动modbus tcp服务
	go StartMbserver()

	// 初始化一个PID服务
	StartPIDServer()
}
