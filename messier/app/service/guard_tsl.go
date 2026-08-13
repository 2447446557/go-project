package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/iot/guard/device"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/frame/g"
)

// DeleteDeviceTSL
// @Summary 设备模版的删除
// @Description 设备模版的删除
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param  id formData string true "设备模板ID"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl [DELETE]
func DeleteDeviceTSL(data *define.TslId) error {
	deviceTsl, err := dao.GuardDeviceTsl.GetById(data.Id)
	if err != nil {
		return err
	}
	if deviceTsl == nil {
		return fmt.Errorf("设备模型不存在")
	}
	tx, err := g.DB().Begin()
	if err != nil {
		glog.Errorf("数据库事务创建失败,err:%v", err)
		return gerror.New("数据库连接失败")
	}
	err = device.DeleteDeviceTSL(data.Id, deviceTsl.Plugin, tx)
	if err != nil {
		tx.Rollback()
		return err
	}

	if deviceTsl.RemoteId > 0 {
		err = dao.GuardDeviceTslRemote.Remove(deviceTsl.RemoteId, tx)
		if err != nil {
			tx.Rollback()
			return err
		}
	}
	tx.Commit()
	return nil
}

// ModifyDeviceTSL
// @Summary 设备模版的修改
// @Description 设备模版的修改
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param id formData integer true "设备模板ID"
// @Param name formData string false "设备模板名字"
// @Param explain formData string false "设备模板解释说明"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl [PUT]
func ModifyDeviceTSL(data *define.ModifyTslInfo) error {
	deviceTsl, err := dao.GuardDeviceTsl.GetById(data.Id)
	if err != nil {
		return err
	}
	if deviceTsl == nil {
		return fmt.Errorf("设备模板ID错误")
	}

	ok, err := dao.GuardDeviceTsl.CheckDeviceExistWithId(data.Id, data.TSLName)
	if err != nil {
		return err
	}
	if ok {
		return fmt.Errorf("设备模板名称已存在")
	}
	return g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		err = device.ModifyDeviceTSLExplain(data.Id, data.TSLName, data.TSLExplain)
		if err != nil {
			return err
		}
		return dao.GuardDeviceTsl.UpdateExplain(data.Id, data.TSLName, data.TSLExplain, tx)
	})
}

// GetDeviceTSL
// @Summary 获取所有的TSL
// @Description 获取所有的TSL
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param page_num query integer true "页码"
// @Param page_size query integer true "每页个数"
// @Param status query integer true "启停状态0 全部 1 启用 2 停用 "
// @Success 200 {object} response.Response{data=define.TSLInfoTemplateRes}  "成功返回"
// @Router /api/v1/guard/device/tsl [GET]
func GetDeviceTSL(data *define.TslList) (*define.TSLInfoTemplateRes, error) {
	var before = make([]*device.DeviceTSLTemplate, 0)
	var afterLimitData = make([]*device.DeviceTSLTemplate, 0)
	var ret = make([]*define.TSLInfoTemplate, 0)
	var start, end int
	var res = &define.TSLInfoTemplateRes{}
	if data.Status > 0 {
		for _, v := range device.DeviceTSLMap {
			if v.Status == data.Status {
				before = append(before, v)
			}
		}
		res.Total = len(before)
		start, end = slicePage(data.PageNum, data.PageSize, len(before))
		afterLimitData = before[start:end]
	} else {
		start, end = slicePage(data.PageNum, data.PageSize, len(device.DeviceTSLMap))
		res.Total = len(device.DeviceTSLMap)
		afterLimitData = device.DeviceTSLMap[start:end]
	}
	for _, v := range afterLimitData {
		tslInfo := &define.TSLInfoTemplate{
			Id:      v.Id,
			Name:    v.Name,
			Explain: v.Explain,
			Plugin:  v.Plugin,
			Source:  v.Source,
			Status:  v.Status,
			Version: v.Version,
			Date:    v.Date,
		}
		ret = append(ret, tslInfo)
	}
	res.List = ret
	return res, nil
}

// GetDeviceTSLContents
// @Summary 根据TSL名字获取设备TSL的内容
// @Description 根据TSL名字获取设备TSL的内容
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param tslName query string true "设备模板名字"
// @Success 200 {object} response.Response{data=define.DeviceTSLTemplateInfo}  "成功返回"
// @Router /api/v1/guard/device/tsl/contents [GET]
func GetDeviceTSLContents(data *define.TslName) (*define.DeviceTSLTemplateInfo, error) {
	tslInfo := define.DeviceTSLTemplateInfo{}

	tslName := data.TSLName
	for _, v := range device.DeviceTSLMap {
		if v.Name == tslName {
			tslInfo.Services = v.Services
			tslInfo.Properties = make([]define.DeviceTSLPropertyTemplateInfo, 0)
			property := define.DeviceTSLPropertyTemplateInfo{}
			for _, p := range v.Properties {
				property.Name = p.Name
				property.Explain = p.Explain
				property.AccessMode = p.AccessMode
				property.Type = p.Type
				property.IsCollection = p.IsCollection
				property.Ct = p.Ct
				property.Unit = p.Unit
				switch p.Type {
				case device.PropertyTypeUInt32:
					fallthrough
				case device.PropertyTypeInt32:
					{
						intUintPropertyParam := define.DeviceTSLPropertyIntUintParamTemplate{
							Min:         p.Params.Min,
							Max:         p.Params.Max,
							MinMaxAlarm: p.Params.MinMaxAlarm,
							Step:        p.Params.Step,
							StepAlarm:   p.Params.StepAlarm,
							Trend:       p.Params.Trend,
							TrendAlarm:  p.Params.TrendAlarm,
							Rate:        p.Params.Rate,
							RateAlarm:   p.Params.RateAlarm,
						}
						property.Params = intUintPropertyParam
					}
				case device.PropertyTypeDouble:
					{
						doublePropertyParam := define.DeviceTSLPropertyDoubleParamTemplate{
							Min:         p.Params.Min,
							Max:         p.Params.Max,
							MinMaxAlarm: p.Params.MinMaxAlarm,
							Step:        p.Params.Step,
							StepAlarm:   p.Params.StepAlarm,
							Decimals:    p.Params.Decimals,
							Trend:       p.Params.Trend,
							TrendAlarm:  p.Params.TrendAlarm,
							Rate:        p.Params.Rate,
							RateAlarm:   p.Params.RateAlarm,
						}
						property.Params = doublePropertyParam
					}
				case device.PropertyTypeString:
					{
						stringPropertyParam := define.DeviceTSLPropertyStringParamTemplate{
							DataLength:      p.Params.DataLength,
							DataLengthAlarm: p.Params.DataLengthAlarm,
						}
						property.Params = stringPropertyParam
					}
				}
				tslInfo.Properties = append(tslInfo.Properties, property)
			}
			return &tslInfo, nil
		}
	}
	return nil, errors.New("tslName is not exist")
}

// SetDeviceTSLStatus
// @Summary 设备模版的启停设置
// @Description 设备模版的修改
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param id formData integer true "设备模板ID"
// @Param status formData integer true " 2 停用；1 启用"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl/status [PUT]
func SetDeviceTSLStatus(data *define.SetTslStatus) error {
	deviceTsl, err := dao.GuardDeviceTsl.GetById(data.Id)
	if err != nil {
		return err
	}
	if deviceTsl == nil {
		return fmt.Errorf("设备模板ID错误")
	}
	if deviceTsl.Status == data.Status {
		return nil
	}
	return g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		err = device.SetDeviceTSLStatus(data.Id, deviceTsl.Plugin, data.Status)
		if err != nil {
			return err
		}
		err = dao.GuardDeviceTsl.UpdateStatus(data.Id, data.Status, tx)
		if err != nil {
			return err
		}
		return nil
	})
}

func slicePage(page, pageSize, nums int) (sliceStart, sliceEnd int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10 //设置一页默认显示的记录数
	}

	// 总页数
	pageCount := int(math.Ceil(float64(nums) / float64(pageSize)))
	if page > pageCount {
		return 0, 0
	}
	sliceStart = (page - 1) * pageSize
	sliceEnd = sliceStart + pageSize

	if sliceStart > nums {
		return 0, 0
	}
	if sliceEnd > nums {
		sliceEnd = nums
	}
	if pageSize > nums {
		return 0, nums
	}
	return sliceStart, sliceEnd
}
