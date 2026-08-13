package api

import (
	"github.com/gogf/gf/net/ghttp"
	"messier/app/model"
	"messier/app/service"
)

type configKey struct {
	SystemBase
}

var ConfigKey = new(configKey)

func (c *configKey) GetConfigByKey(r *ghttp.Request) {
	var data *model.SysConfigKey
	if err := r.Parse(&data); err != nil {
		c.FailJsonExit(r, err.Error())
	}

	ret, err := service.SysConfig.GetConfigByKey(data)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, ret)
}

func (c *configKey) SetConfigValue(r *ghttp.Request) {
	var data *model.SysConfigBase
	if err := r.Parse(&data); err != nil {
		c.FailJsonExit(r, err.Error())
	}

	err := service.SysConfig.SetConfigValue(data)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}

}
