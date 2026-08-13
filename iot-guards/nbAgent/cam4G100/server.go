package cam4G100

import (
	"time"

	"github.com/gogf/gf/net/gtcp"
	"github.com/gogf/gf/os/gcfg"
	log "github.com/gogf/gf/os/glog"
)

// 包标志
const CAM4G100_FLAG = "cam4G100"

// 心跳请求URL
var CAM4G100_CHECKINURL = ""

// 图像保存URL（图像为base64字符串）
var CAM4G100_SAVEIMAGEURL = ""

func NewCam4G100Server(server string, checkinUrl string, saveImageUrl string) {
	log.Info("cam4G100 server start...")
	CAM4G100_CHECKINURL = checkinUrl
	CAM4G100_SAVEIMAGEURL = saveImageUrl
	gtcp.NewServer(server, func(conn *gtcp.Conn) {
		defer conn.Close()
		log.Info(conn.RemoteAddr(), "connected.")

		timeoutCfg := gcfg.Instance().GetInt("cam4G100.timeout")
		if timeoutCfg == 0 {
			timeoutCfg = 15 * 60 * 1000
		}
		timeout := time.Duration(timeoutCfg) * time.Millisecond
		//通讯循环处理
		loopProcess(conn, timeout)
		log.Info(conn.RemoteAddr(), "closed.")
	}).Run()
}
