package router

import (
	"messier/app/api"
	"messier/app/middleware"
	"messier/app/sse"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

func init() {
	s := g.Server()
	s.Group("/system", func(group *ghttp.RouterGroup) {
		//gToken拦截器
		api.GfToken.Middleware(group)
		//context拦截器
		group.Middleware(middleware.Ctx, middleware.Auth)
		//后台操作日志记录
		group.Hook("/*", ghttp.HookAfterOutput, api.SysOperLog.OperationLog)

		//清除缓存
		group.Group("/cache", func(group *ghttp.RouterGroup) {
			group.DELETE("/clear", api.Cache.Clear)
		})
		//用户相关
		group.Group("/user", func(group *ghttp.RouterGroup) {
			//获取用户信息
			group.GET("/getInfo", api.User.GetInfo)
			//获取用户菜单
			group.GET("/getRouters", api.User.GetRouters)
			//个人中心
			group.GET("/profile", api.UserProfile.Profile)
			//修改用户信息
			group.PUT("/edit", api.UserProfile.Edit)
			//修改密码
			group.PUT("/updatePwd", api.UserProfile.UpdatePwd)
		})
		//配置相关
		group.Group("/config", func(group *ghttp.RouterGroup) {
			//获取字典分类列表
			group.GET("/dict/type/list", api.DictType.List)
			group.POST("/dict/type/add", api.DictType.Add)
			group.GET("/dict/type/one", api.DictType.Get)
			group.PUT("/dict/type/edit", api.DictType.Edit)
			group.DELETE("/dict/type/delete", api.DictType.Delete)
			group.GET("/dict/type/optionSelect", api.DictType.OptionSelect)
			//字典数据
			group.GET("/dict/data/getDictData", api.DictData.GetDictData)
			group.GET("/dict/data/list", api.DictData.List)
			group.POST("/dict/data/add", api.DictData.Add)
			group.GET("/dict/data/one", api.DictData.Get)
			group.PUT("/dict/data/edit", api.DictData.Edit)
			group.DELETE("/dict/data/delete", api.DictData.Delete)
			// 配置
			group.GET("/info/getByKey", api.ConfigKey.GetConfigByKey)
			group.PUT("/info/update", api.ConfigKey.SetConfigValue)
		})
		// 权限管理
		group.Group("/auth", func(group *ghttp.RouterGroup) {
			//菜单管理
			group.GET("menuList", api.AuthRule.MenuList)
			group.GET("getMenus", api.AuthRule.GetMenus)
			group.POST("addMenu", api.AuthRule.AddMenuPost)
			group.GET("modelOptions", api.AuthRule.ModelOptions)
			group.GET("menu", api.AuthRule.GetMenu)
			group.PUT("editMenu", api.AuthRule.EditPost)
			group.DELETE("deleteMenu", api.AuthRule.DeleteMenu)

			//用户管理
			group.GET("userList", api.User.UserList)
			group.GET("userGet", api.User.Get)
			group.GET("usersGet", api.User.UsersGet)
			group.POST("addUser", api.User.AddUser)
			group.GET("getEditUser", api.User.GetEditUser)
			group.PUT("editUser", api.User.EditUser)
			group.POST("resetUserPwd", api.User.ResetUserPwd)
			group.POST("changeUserStatus", api.User.ChangeUserStatus)
			group.DELETE("deleteUser", api.User.DeleteUser)
		})
		//系统监控
		group.Group("/monitor", func(group *ghttp.RouterGroup) {
			group.GET("/sse", sse.Handler)
			//定时任务管理
			group.Group("/job", func(group *ghttp.RouterGroup) {
				group.GET("list", api.SysJob.List)
				group.POST("add", api.SysJob.Add)
				group.GET("get", api.SysJob.Get)
				group.PUT("edit", api.SysJob.Edit)
				group.PUT("start", api.SysJob.Start)
				group.PUT("stop", api.SysJob.Stop)
				group.PUT("run", api.SysJob.Run)
				group.DELETE("delete", api.SysJob.Delete)
			})
			//服务监控
			group.Group("/server", func(group *ghttp.RouterGroup) {
				group.GET("info", api.SysMonitor.Info)
			})
			//登录日志
			group.Group("/loginLog", func(group *ghttp.RouterGroup) {
				group.GET("list", api.SysLoginLog.List)
				group.DELETE("delete", api.SysLoginLog.Delete)
				group.DELETE("clear", api.SysLoginLog.Clear)
			})
			//操作日志
			group.Group("/operaLog", func(group *ghttp.RouterGroup) {
				group.GET("list", api.SysOperLog.List)
				group.GET("detail", api.SysOperLog.Detail)
				group.DELETE("delete", api.SysOperLog.Delete)
				group.DELETE("clear", api.SysOperLog.Clear)
			})
			//网关日志
			group.Group("/gateway", func(group *ghttp.RouterGroup) {
				group.GET("list", api.SysGatewayLog.List)
				group.DELETE("clear", api.SysGatewayLog.Clear)
				group.POST("add", api.SysGatewayLog.Add)
			})
			//网络设置
			group.Group("/network", func(group *ghttp.RouterGroup) {
				group.PUT("edit", api.NetWorkData.ApiModifyNetwork)
				group.GET("get", api.NetWorkData.GetNetwork)
				group.GET("list", api.NetWorkData.GetNetworkList)
				group.GET("info", api.NetWorkData.GetHostInfo)
				group.GET("cpu", api.NetWorkData.GetCpuPercent)
				group.GET("mem", api.NetWorkData.GetMemPercent)
				group.GET("disk", api.NetWorkData.GetDiskPercent)
			})
			//备份、升级
			group.Group("/upgrade", func(group *ghttp.RouterGroup) {
				group.POST("local", api.UpgradeData.LocalUpdate)
				group.POST("online", api.UpgradeData.OnlineUpdate)
				group.GET("reboot", api.UpgradeData.SystemReboot)
				group.GET("backup", api.UpgradeData.SystemBackup)
				group.POST("restore", api.UpgradeData.SystemRestore)
			})

			//通知设置
			group.Group("/notify", func(group *ghttp.RouterGroup) {
				group.POST("add", api.NotifyData.Add)
				group.PUT("edit", api.NotifyData.Edit)
				group.GET("list", api.NotifyData.List)
				group.GET("get", api.NotifyData.Get)
				group.DELETE("delete", api.NotifyData.Delete)
				group.PUT("status", api.NotifyData.SetStatus)
			})

			// 设备统计
			group.Group("/iot", func(group *ghttp.RouterGroup) {
				group.GET("/device", api.GuardBase.GetDeviceCount)
				group.GET("/comm", api.GuardBase.GetCommCount)
			})
		})
		group.POST("/restart", api.UpgradeData.SystemRestart)
	})
	// IOT Guard 服务
	Guard()
	// Debug 服务
	Debug()

	// 控制服务
	s.Group("/device", func(group *ghttp.RouterGroup) {
		//后台操作日志记录
		group.Hook("/*", ghttp.HookAfterOutput, api.SysOperLog.OperationLog)
		group.POST("control", api.Device.Control)

	})
}
