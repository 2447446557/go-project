package api

import (
	"github.com/gogf/gf/util/gvalid"
	"messier/app/iot/setting"
	"messier/app/service"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

type networkData struct {
	SystemBase
}

var NetWorkData = new(networkData)

func (c *networkData) GetNetworkList(r *ghttp.Request) {
	ret, err := service.SysNetwork.GetNetworkParam()
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "获取网络配置失败")
	}
	c.SusJsonExit(r, ret)
}

func (c *networkData) ApiModifyNetwork(r *ghttp.Request) {
	var data setting.NetworkConfigParamTemplate
	if err := r.Parse(&data); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.SysNetwork.ModifyNetworkConfigParam(data)
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "修改网络配置失败")
	}
	c.SusJsonExit(r)
}

func (c *networkData) GetNetwork(r *ghttp.Request) {
	name := r.GetString("name")
	ret, err := service.SysNetwork.GetNetwork(name)
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "获取网络配置失败")
	}
	c.SusJsonExit(r, ret)
}

func (c *networkData) GetCpuPercent(r *ghttp.Request) {
	ret, err := service.SysNetwork.GetCpuPercent()
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "获取CPU信息失败")
	}
	c.SusJsonExit(r, ret)
}

func (c *networkData) GetMemPercent(r *ghttp.Request) {

	ret, err := service.SysNetwork.GetMemPercent()
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "获取网络配置失败")
	}
	c.SusJsonExit(r, ret)
}

func (c *networkData) GetDiskPercent(r *ghttp.Request) {
	ret, err := service.SysNetwork.GetDiskPercent()
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "获取网络配置失败")
	}
	c.SusJsonExit(r, ret)
}

func (c *networkData) GetHostInfo(r *ghttp.Request) {
	ret, err := service.SysNetwork.GetHostInfo()
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "获取系统信息失败")
	}
	c.SusJsonExit(r, ret)
}
