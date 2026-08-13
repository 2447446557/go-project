package router

import (
	"messier/app/api"
	"messier/app/middleware"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

func Guard() {
	g.Server().Group("/api/v1/guard", func(group *ghttp.RouterGroup) {
		//gToken拦截器
		api.GfToken.Middleware(group)

		group.Middleware(middleware.Ctx, middleware.Auth)
		group.Group("/device", func(deviceRouter *ghttp.RouterGroup) {
			//删除设备物模型
			deviceRouter.DELETE("/tsl", api.Tsl.DeleteDeviceTSL)
			//修改设备物模型
			deviceRouter.PUT("/tsl", api.Tsl.ModifyDeviceTSL)
			//设置设备物模型状态
			deviceRouter.PUT("/tsl/status", api.Tsl.SetDeviceTSLStatus)
			//查看设备物模型
			deviceRouter.GET("/tsl", api.Tsl.GetDeviceTSL)
			//查看设备物模型内容
			deviceRouter.GET("/tsl/contents", api.Tsl.GetDeviceTSLContents)
			//导入设备物模型插件
			deviceRouter.POST("/tsl/plugin", api.Tsl.ImportDeviceTSLPlugin)
			//导出设备物模型插件
			deviceRouter.GET("/tsl/plugin", api.Tsl.ExportDeviceTSLPlugin)

			//增加设备物模型属性
			deviceRouter.POST("/tsl/property", api.Tsl.AddDeviceTSLProperty)
			//修改设备物模型属性
			deviceRouter.PUT("/tsl/property", api.Tsl.ModifyDeviceTSLProperty)
			//删除设备物模型属性
			deviceRouter.DELETE("/tsl/properties", api.Tsl.DeleteDeviceTSLProperties)
			//查看设备物模型属性
			deviceRouter.GET("/tsl/properties", api.Tsl.GetDeviceTSLProperties)

			//增加设备物模型服务
			deviceRouter.POST("/tsl/service", api.Tsl.AddDeviceTSLService)
			//修改设备物模型服务
			deviceRouter.PUT("/tsl/service", api.Tsl.ModifyDeviceTSLService)
			//删除设备物模型服务
			deviceRouter.DELETE("/tsl/services", api.Tsl.DeleteDeviceTSLServices)

			//获取通信接口
			deviceRouter.GET("/commInterface", api.TslComm.GetCommInterface)
			//增加通信接口
			deviceRouter.POST("/commInterface", api.TslComm.AddCommInterface)
			// 修改通信接口
			deviceRouter.PUT("/commInterface", api.TslComm.ModifyCommInterface)
			// 启停通信接口
			deviceRouter.PUT("/commInterface/status", api.TslComm.SetCommInterfaceStatus)
			// 删除通信接口
			deviceRouter.DELETE("/commInterface", api.TslComm.DeleteCommInterface)
			// 获取通讯类型
			deviceRouter.GET("/commType", api.TslComm.GetCommType)

			//增加采集接口
			deviceRouter.POST("/interface", api.TslInterface.AddInterface)
			//修改采集接口
			deviceRouter.PUT("/interface", api.TslInterface.ModifyInterface)
			//删除采集接口
			deviceRouter.DELETE("/interface", api.TslInterface.DeleteInterface)
			//获取接口信息
			deviceRouter.GET("/interface", api.TslInterface.GetInterfaceInfo)
			//获取所有接口信息
			deviceRouter.GET("/allInterface", api.TslInterface.GetAllInterfaceInfo)
			//启停采集接口
			deviceRouter.PUT("/interface/status", api.TslInterface.SetInterfaceStatus)

			//向采集接口发送透传数据
			deviceRouter.POST("/interface/directData", api.TslInterface.SendDirectDataToCollInterface)

			//增加节点
			deviceRouter.POST("/node", api.TslNode.AddNode)
			//修改单个节点
			deviceRouter.PUT("/node", api.TslNode.ModifyNode)
			//修改多个节点
			deviceRouter.PUT("/nodes", api.TslNode.ModifyNodes)
			//查看节点
			deviceRouter.GET("/node", api.TslNode.GetNode)
			//修改节点采集状态
			deviceRouter.PUT("/node/status", api.TslNode.ModifyNodeStatus)
			//查看节点变量
			deviceRouter.GET("/nodeVariable", api.TslNode.GetNodeVariableFromCache)

			//查看节点历史变量
			deviceRouter.GET("/nodeHistoryVariable", api.TslNode.GetNodeHistoryVariableFromCache)

			//查看节点变量实时值
			deviceRouter.GET("/nodeRealVariable", api.TslNode.GetNodeReadVariable)
			//删除节点
			deviceRouter.DELETE("/node", api.TslNode.DeleteNode)

			//查看节点验证信息
			deviceRouter.GET("/node/verify", api.TslNodeVerify.GetNodeVerify)
			//更新节点验证信息
			deviceRouter.PUT("/node/verify", api.TslNodeVerify.CreateNodeVerify)

			//调用节点服务
			deviceRouter.POST("/service", api.TslNode.InvokeService)

			// 上报接口
			deviceRouter.GET("/report", api.Report.GetReportList)
			deviceRouter.GET("/report/type", api.Report.GetReportType)
			deviceRouter.POST("/report", api.Report.AddIotReport)
			deviceRouter.PUT("/report", api.Report.UpdateIotReport)
			deviceRouter.PUT("/report/status", api.Report.UpdateReportStatus)
			deviceRouter.DELETE("/report", api.Report.DeleteIotReport)

			deviceRouter.GET("/report/node/{id}", api.ReportNode.GetDeviceNodeByReportId)
			deviceRouter.PUT("/report/node/bind", api.ReportNode.ReportBindDeviceNode)
			deviceRouter.GET("/report/node/status/{id}", api.ReportNode.GetReportNodeStatus)
			deviceRouter.GET("/report/node/list/{id}", api.ReportNode.GetReportNodeList)

			deviceRouter.POST("/import", api.DeviceInfoImport.ImportDeviceInfo)

			// 上报规则
			deviceRouter.GET("/report/rule/list", api.ReportRule.GetRuleList)
			deviceRouter.POST("/report/rule", api.ReportRule.AddReportRule)
			deviceRouter.PUT("/report/rule", api.ReportRule.UpdateReportRule)
			deviceRouter.DELETE("/report/rule", api.ReportRule.DeleteReportRule)
			deviceRouter.GET("/report/rule/device/list", api.ReportRule.DeviceList)
			deviceRouter.PUT("/report/rule/device", api.ReportRule.IncludesDevice)
			deviceRouter.PUT("/report/rule/status", api.ReportRule.ReportRuleStatus)

			// 留存数据接口
			deviceRouter.GET("/data/lost", api.DataLost.GetLostData)
			deviceRouter.PUT("/data/lost", api.DataLost.SendLostData)
			deviceRouter.DELETE("/data/lost", api.DataLost.DelLostData)
		})

		// 服务管理
		group.Group("/service", func(serviceRouter *ghttp.RouterGroup) {
			// 服务基本操作
			serviceRouter.GET("/list", api.GuardService.GetServiceList)
			serviceRouter.POST("/", api.GuardService.AddService)
			serviceRouter.PUT("/", api.GuardService.ModifyService)
			serviceRouter.DELETE("/", api.GuardService.DeleteService)
			serviceRouter.PUT("/status", api.GuardService.SetServiceStatus)
			serviceRouter.GET("/", api.GuardService.GetServiceById)
			serviceRouter.GET("/all", api.GuardService.GetAllServices)
			serviceRouter.GET("/types", api.GuardService.GetServiceTypes)

			// 服务映射路由
			serviceRouter.GET("/mapping/list", api.GuardService.GetServiceMappingList)
			serviceRouter.POST("/mapping", api.GuardService.AddServiceMapping)
			serviceRouter.PUT("/mapping", api.GuardService.UpdateServiceMapping)
			serviceRouter.DELETE("/mapping", api.GuardService.DeleteServiceMapping)

			// Modbus寄存器数据路由
			serviceRouter.GET("/register-data", api.GuardService.GetModbusRegisterData)
			serviceRouter.PUT("/register", api.GuardService.SetModbusRegisterByMapping)
		})
	})
}
