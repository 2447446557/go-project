package nbw0129

import (
	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/net/gtcp"
)

func NewNbw0129Server(server string) {
	log.Info("nbw server start...")
	gtcp.NewServer(server, func(conn *gtcp.Conn) {
		defer conn.Close()
		log.Info(conn.RemoteAddr(), "connected.")
		//通讯循环处理
		loopProcess(conn)
	}).Run()
}
