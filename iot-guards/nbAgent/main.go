package main

import (
	//	"nbiot-guard/cam4G100"
	//"nbiot-guard/db"
	"nbiot-guard/nbe0923"
	"nbiot-guard/restXHYB"

	//"nbiot-guard/nbw0129"
	"os"
	"time"

	"github.com/gogf/gf/os/gcfg"
	log "github.com/gogf/gf/os/glog"
)

func init() {
	// log.SetLogFuncCall(true)
	// log.SetLogFuncCallDepth(3)

}

func main() {
	log.Info("RPG start...")
	log.SetFlags(log.F_TIME_DATE | log.F_TIME_MILLI | log.F_FILE_SHORT)

	// 缓存数据库初始化
	//db.Init()

	//
	// cam4G100Servers := gcfg.Instance().GetStrings("servers.cam4G100")
	// log.Info("cam4G100 server :", cam4G100Servers)

	// cam4G100URL := gcfg.Instance().GetStrings("urls.cam4G100")
	// if len(cam4G100Servers) != len(cam4G100URL) {
	// 	log.Error("cam4G100 server and url not match")
	// 	os.Exit(-1)
	// }
	// saveUrlBase64Image := gcfg.Instance().GetString("save.base64Image")

	// for k, s := range cam4G100Servers {
	// 	go cam4G100.NewCam4G100Server(s, cam4G100URL[k], saveUrlBase64Image)
	// }
	// for {
	// 	time.Sleep(600 * time.Second)
	// }
	// return
	//
	nbe := gcfg.Instance().GetStrings("servers.nbe")
	if len(nbe) < 1 {
		os.Exit(-1)
	}
	log.Info("nbe server :", nbe)

	nbeUrl := gcfg.Instance().GetStrings("urls.nbe")
	if len(nbe) != len(nbeUrl) {
		log.Error("")
		os.Exit(-1)
	}

	for k, s := range nbe {
		//获取超时检查时间
		nbe_liveCheckTimeoutSeconds := gcfg.Instance().GetInt64("nbe_liveCheckTimeoutSeconds")
		if nbe_liveCheckTimeoutSeconds == 0 {
			nbe_liveCheckTimeoutSeconds = 3600
		}

		go nbe0923.Nbe0923GuardServer(s, nbeUrl[k], nbe_liveCheckTimeoutSeconds)
	}

	//go restXHYB.Server()

	// go nbw0129.NewNbw0129Server("0.0.0.0:8712")

	// //39.101.211.113,8320
	// //NB电表读取测试服务
	// go nbe0923.NewNbe0923ReadServer("0.0.0.0:8320")

	// //建投科大项目临时测试用
	// go nbe0923.NewNbe0923Server("0.0.0.0:8322")

	// //建投科大项目正式服务器
	// go nbe0923.NewNbe0923Server("0.0.0.0:8511")

	for {
		time.Sleep(600 * time.Second)
		log.Info("rpg lanuched...")
	}
}
