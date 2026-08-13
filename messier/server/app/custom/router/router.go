package router

import (
	"messier-server/app/custom/api"
	api2 "messier-server/app/system/api"
	"messier-server/middleware"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

func init() {
	s := g.Server()
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Group("/custom", func(group *ghttp.RouterGroup) {
			//gToken拦截器
			api2.GfToken.Middleware(group)
			//context拦截器
			group.Middleware(middleware.Ctx, middleware.Auth)
			// 插件
			group.Group("/plugInUnit", func(group *ghttp.RouterGroup) {
				group.GET("get", api.PlugInUnit.Get)
				group.GET("list", api.PlugInUnit.List)
				group.GET("smallList", api.PlugInUnit.SmallList)
				group.DELETE("delete", api.PlugInUnit.Delete)
				group.POST("publish", api.PlugInUnit.Publish)
				group.GET("historyVersion", api.PlugInUnit.HistoryVersion)

				// 自定义插件
				group.POST("customAdd", api.PlugInUnit.CustomAdd)
				group.PUT("customEdit", api.PlugInUnit.CustomEdit)
				group.GET("downloadPlug", api.PlugInUnit.DownLoadPlug)
				// 图片
				group.POST("uploadImg", api.PlugInUnit.UploadImageToLocal)
				group.GET("downloadImg", api.PlugInUnit.DownLoadImageToLocal)
				// 主程序
				group.POST("mainAdd", api.PlugInUnit.MainAdd)
				group.GET("mainVersion", api.PlugInUnit.MainVersion)
				group.GET("downloadMain", api.PlugInUnit.DownLoadMain)
			})
			// 品牌
			group.Group("/brand", func(group *ghttp.RouterGroup) {
				group.GET("list", api.Brand.List)
				group.POST("add", api.Brand.Add)
				group.GET("get", api.Brand.Get)
				group.PUT("edit", api.Brand.Edit)
				group.DELETE("delete", api.Brand.Delete)
				group.GET("tree", api.Brand.TreeSelect)
			})
		})
	})
}
