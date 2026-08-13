package main

import (
	"context"
	"fmt"
	"messier/app"
	"messier/app/api"
	"messier/app/middleware"
	"messier/app/util/common"
	"messier/app/util/report/mqttV5"
	"messier/cron"
	"runtime"
	"time"

	"github.com/gogf/gf/os/gtime"

	"github.com/gogf/gf/net/ghttp"

	"github.com/gogf/gf/os/glog"

	_ "messier/boot"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/swagger"
)

var (
	AppName       string
	Version       string
	BuiltTime     string
	CommitID      string
	SwaggerEnable = g.Cfg().GetBool("swagger.enable") //接口文档生成
	SystemType    = runtime.GOOS
)

func systemInitLog() {
	common.SystemType = SystemType
	if len(AppName) == 0 {
		glog.Debugf("messier-dev build")
		common.SystemVersion = "messier-dev"
		common.BuiltTime = gtime.Now().String()
	} else {
		glog.Info(AppName, " ", Version, " ", BuiltTime, " ", CommitID)
		common.SystemVersion = Version
		common.BuiltTime = BuiltTime
	}
	glog.Info(fmt.Sprintf("Copyright © 2015 - %d Bai Qing Energy.", time.Now().Year()))
}

func main() {
	systemInitLog()
	glog.SetDefaultLogger(g.Log())
	//API文档生成函数
	if SwaggerEnable {
		go func() {
			err := GenerateSwaggerFiles("public/apiDoc")
			if err != nil {
				glog.Errorf("init swagger failed,err:%v", err)
			}
		}()
	}
	app.Init(context.TODO())
	cron.ClearLog(context.TODO())
	cron.LostDataCron(context.TODO())
	// 启动HTTP服务器
	s := g.Server()
	s.Use(middleware.CORS)
	s.Plugin(&swagger.Swagger{})
	s.SetDumpRouterMap(false)
	s.BindHandler("/system/version", func(r *ghttp.Request) {
		r.Response.Write(g.Map{"version": Version})
	})
	s.Group("/stage-api", func(group *ghttp.RouterGroup) {

		//上传的文件允许跨域请求
		group.Hook("/pub_upload/*", ghttp.HookBeforeServe, func(r *ghttp.Request) {
			r.Response.CORSDefault()
		})
		group.Group("/captcha", func(group *ghttp.RouterGroup) {
			group.GET("/get", api.Captcha.Img)
		})
	})
	go s.Run()
	<-mqttV5.ExitChan
}
