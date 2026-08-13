package util

import (
	"messier/app/dao"
	"messier/app/model"

	"github.com/gogf/gf/os/glog"
)

func LoadConfig(protocol string) ([]*model.Report, bool) {
	config, err := dao.Report.GetAllClientByProtocol(protocol)
	if err != nil {
		glog.Errorf("初始化mqtt客户端失败.err:%v", err)
		return nil, false
	}
	return config, true
}
