package service

import (
	"context"
	"messier/app/dao"

	"github.com/gogf/gf/os/glog"
)

// initServices 初始化服务管理
func InitServices(ctx context.Context) {
	// 获取所有启用的服务
	services, err := dao.GuardService.GetByStatus(1) // 1表示启用状态
	if err != nil {
		glog.Errorf("获取启用的服务列表失败: %v", err)
		return
	}

	// 启动所有启用的ModbusTCP服务
	for _, svc := range services {
		if svc.Type == "modbusTcp" {
			err := StartModbusTcpServer(svc.Port, svc.Id)
			if err != nil {
				glog.Errorf("启动ModbusTCP服务失败 [端口:%d]: %v", svc.Port, err)
			} else {
				glog.Infof("ModbusTCP服务已启动 [端口:%d]", svc.Port)
			}
		}
	}
}
