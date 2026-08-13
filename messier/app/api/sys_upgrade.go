package api

import (
	"github.com/gogf/gf/os/gfile"
	"messier/app/define"
	"messier/app/service"

	"github.com/gogf/gf/util/gvalid"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

type upgradeData struct {
	SystemBase
}

var UpgradeData = new(upgradeData)

func (c *upgradeData) LocalUpdate(r *ghttp.Request) {
	file := r.GetUploadFile("file")
	if file == nil {
		c.FailJsonExit(r, "未上传任何文件")
	}
	err := service.SysUpgrade.LocalUpdate(file)
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "本地升级失败")
	}
	c.SusJsonExit(r)
}

func (c *upgradeData) OnlineUpdate(r *ghttp.Request) {
	var data *define.OnlineData
	if err := r.Parse(&data); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.SysUpgrade.OnlineUpdate(data)
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r)
}

func (c *upgradeData) SystemReboot(r *ghttp.Request) {
	err := service.SysUpgrade.SystemReboot()
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "重启服务失败")
	}
	c.SusJsonExit(r)
}

// SystemBackup 配置文件备份
// @Summary 配置文件备份
// @X-module  {"name": "system"}
// @Tags 文件,20221102NEW
// @Accept json
// @Produce  octet-stream
// @Success 200 {object} response.Response{} "成功返回"
// @Router /system/monitor/upgrade/backup [get]
func (c *upgradeData) SystemBackup(r *ghttp.Request) {
	dir := gfile.SelfDir()
	path := dir + "/config/config.toml"
	c.SusFileExit(r, path)
}

func (c *upgradeData) SystemRestore(r *ghttp.Request) {
	file := r.GetUploadFile("file")
	if file == nil {
		c.FailJsonExit(r, "未上传任何文件")
	}
	err := service.SysUpgrade.SystemRestore(file)
	if err != nil {
		g.Log().Error(err)
		c.FailJsonExit(r, "还原配置失败")
	}
	c.SusJsonExit(r)
}

// SystemRestart 服务重启
func (c *upgradeData) SystemRestart(r *ghttp.Request) {
	// 执行重启操作
	err := service.SysUpgrade.Restart()
	// 返回响应
	data := "重启成功"
	if err != nil {
		data = "重启失败：" + err.Error()
		c.FailJsonExit(r, data)
	} else {
		c.SusJsonExit(r)
	}
}
