package service

import (
	"context"
	"fmt"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
	"messier/app/dao"
	"messier/app/model"
	"messier/app/model/request"
)

type sysConfig struct {
}

var SysConfig = new(sysConfig)

func (s *sysConfig) SelectListByPage(req *model.SysConfigSearchReq) (total, page int, list []*model.SysConfig, err error) {
	config := dao.SysConfig.Ctx(context.TODO())
	if req != nil {
		if req.ConfigName != "" {
			config = config.Where("config_name like ?", "%"+req.ConfigName+"%")
		}
		if req.ConfigType != "" {
			config = config.Where("config_type = ", gconv.Int(req.ConfigType))
		}
		if req.ConfigKey != "" {
			config = config.Where("config_key like ?", "%"+req.ConfigKey+"%")
		}
		if req.BeginTime != "" {
			config = config.Where("create_time >= ? ", req.BeginTime)
		}

		if req.EndTime != "" {
			config = config.Where("create_time<=?", req.EndTime)
		}
	}
	total, err = config.Count()
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取总行数失败")
		return
	}
	if req.PageNum == 0 {
		req.PageNum = 1
	}
	page = req.PageNum
	if req.PageSize == 0 {
		req.PageSize = request.PageSize
	}
	err = config.Page(page, req.PageSize).Order("config_id asc").Scan(&list)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取数据失败")
		return
	}
	return
}

// CheckConfigKeyUniqueAll 验证参数键名是否存在
func (s *sysConfig) CheckConfigKeyUniqueAll(configKey string) error {
	entity, err := dao.SysConfig.Fields(dao.SysConfig.C.ConfigId).FindOne(dao.SysConfig.C.ConfigKey, configKey)
	if err != nil {
		g.Log().Error(err)
		return gerror.New("校验数据失败")
	}
	if entity != nil {
		return gerror.New("参数键名已经存在")
	}
	return nil
}

// AddSave 添加操作
func (s *sysConfig) AddSave(req *model.SysConfigAddReq) (err error) {
	_, err = dao.SysConfig.Insert(req)
	return
}

func (s *sysConfig) GetById(id int) (data *model.SysConfig, err error) {
	err = dao.SysConfig.WherePri(id).Scan(&data)
	return
}

// CheckConfigKeyUnique 检查键是否已经存在
func (s *sysConfig) CheckConfigKeyUnique(configKey string, configId int64) error {
	entity, err := dao.SysConfig.Fields(dao.SysConfig.C.ConfigId).
		FindOne(dao.SysConfig.C.ConfigKey+"=? and "+dao.SysConfig.C.ConfigId+"!=?",
			configKey, configId)
	if err != nil {
		g.Log().Error(err)
		return gerror.New("校验数据失败")
	}
	if entity != nil {
		return gerror.New("参数键名已经存在")
	}
	return nil
}

// EditSave 修改系统参数
func (s *sysConfig) EditSave(req *model.SysConfigEditReq) (err error) {
	_, err = dao.SysConfig.FieldsEx(dao.SysConfig.C.ConfigId, dao.SysConfig.C.CreateBy).
		WherePri(req.ConfigId).Data(req).Update()
	return
}

// DeleteByIds 删除
func (s *sysConfig) DeleteByIds(ids []int) error {
	_, err := dao.SysConfig.Delete(dao.SysConfig.C.ConfigId+" in (?)", ids)
	if err != nil {
		g.Log().Error(err)
		return gerror.New("删除失败")
	}
	return nil
}

// GetConfigByKey
// @Summary 通过key获取配置参数
// @X-module  {"name": "system"}
// @Tags 配置信息,20221102NEW
// @Accept json
// @Produce  json
// @Param config_key query string true "配置Key"      example(demo)
// @Success 0 {object} 	response.Response{data=model.SysConfig} "成功返回"
// @Router  /system/config/info/getByKey [get]
func (s *sysConfig) GetConfigByKey(key *model.SysConfigKey) (config *model.SysConfig, err error) {
	if key.ConfigKey == "" {
		err = gerror.New("参数key不能为空")
		return
	}
	config, err = dao.SysConfig.GetByKey(key.ConfigKey)
	if err != nil {
		return
	}
	return
}

// GetByKey 通过key获取参数（从数据库获取）

// SetConfigValue
// @Summary 通过key设置配置参数
// @X-module  {"name": "system"}
// @Tags 配置信息,20221102NEW
// @Accept json
// @Produce  json
// @Param config_key formData string true "配置Key"      example(demo)
// @Param config_value formData string true "配置Value"      example(demo)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router  /system/config/info/update [PUT]
func (s *sysConfig) SetConfigValue(data *model.SysConfigBase) error {
	config, err := s.GetConfigByKey(&data.SysConfigKey)
	if err != nil {
		return err
	}
	if config == nil {
		return fmt.Errorf("配置Key错误")
	}
	_, err = dao.SysConfig.Update(g.Map{dao.SysConfig.C.ConfigValue: data.ConfigValue},
		g.Map{dao.SysConfig.C.ConfigKey: data.ConfigKey})
	if err != nil {
		glog.Errorf("update sys config failed,err:%v", err)
		return fmt.Errorf("数据库更新失败")
	}
	return nil
}
