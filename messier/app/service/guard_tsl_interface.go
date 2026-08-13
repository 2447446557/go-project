package service

import (
	"context"
	"encoding/hex"
	"fmt"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/iot/guard/device"
	"messier/app/iot/guard/device/commInterface"
	"messier/app/model"
	"messier/app/util/tools"
	"sort"
	"strings"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/errors/gerror"

	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/frame/g"
)

// AddInterface
// @Summary 新增采集接口
// @Description 新增采集接口
// @X-module  {"name":"guard"}
// @Tags collection,20221101NEW
// @Accept json
// @Product json
// @Param data body model.GuardCollection true "采集接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/interface [POST]
func AddInterface(data *model.GuardCollection) error {
	ok, err := dao.GuardCollection.CheckColNameIsExist(data.CollName)
	if err != nil {
		return err
	}
	if ok {
		return fmt.Errorf("采集名称已存在")
	}

	ok = commInterface.CheckCommunicationNameExist(data.CommName)
	if !ok {
		return fmt.Errorf("通讯接口不存在")
	}
	return g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		data.Status = 1
		lastId, e := dao.GuardCollection.Create(data, tx)
		if e != nil {
			return e
		}
		return device.AddCollectInterface(uint(lastId), data)
	})

}

// ModifyInterface
// @Summary 修改采集接口
// @Description 修改采集接口
// @X-module  {"name":"guard"}
// @Tags collection,20221101NEW
// @Accept json
// @Product json
// @Param data body model.GuardCollection true "采集接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/interface [PUT]
func ModifyInterface(data *model.GuardCollection) error {
	exist, err := dao.GuardCollection.CheckColNameIsExistWithId(data.Id, data.CollName)
	if err != nil {
		return err
	}
	if exist {
		return gerror.New("采集接口名称已存在")
	}
	exist, err = dao.GuardCollection.CheckIsExist(gconv.Uint(data.Id))
	if err != nil {
		return nil
	}
	if !exist {
		return gerror.New("采集接口不存在")
	}
	return device.ModifyCollectInterface(data)
}

// DeleteInterface
// @Summary 删除采集接口
// @Description 删除采集接口
// @X-module  {"name":"guard"}
// @Tags collection,20221101NEW
// @Accept json
// @Product json
// @Param data body define.ID true "采集接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/interface [DELETE]
func DeleteInterface(data *define.ID) error {
	ok, err := dao.GuardCollection.CheckIsExist(data.Id)
	if err != nil {
		return nil
	}
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	err = device.DeleteCollectInterface(data.Id)
	if err != nil {
		return err
	}

	return dao.GuardCollection.RemoveById(data.Id)
}

// GetInterfaceInfo
// @Summary 获取采集接口的详情
// @Description 获取采集接口的详情
// @X-module  {"name":"guard"}
// @Tags collection,20221101NEW
// @Accept json
// @Product json
// @Param id query int true "采集接口的ID"
// @Success 200 {object} response.Response{data=define.CollectInterfaceTemplate}  "成功返回"
// @Router /api/v1/guard/device/interface [GET]
func GetInterfaceInfo(data *define.ID) (*define.CollectInterfaceTemplate, error) {
	ok, err := dao.GuardCollection.CheckIsExist(data.Id)
	if err != nil {
		return nil, nil
	}
	if !ok {
		return nil, fmt.Errorf("采集接口不存在")
	}

	coll, ok := device.CollectInterfaceMap.Coll[data.Id]
	if !ok {
		return nil, fmt.Errorf("采集接口不存在")
	}

	collParam := define.CollectInterfaceTemplate{
		CollInterfaceName: coll.CollInterfaceName,
		CommInterfaceName: coll.CommInterfaceName,
		PollPeriod:        coll.PollPeriod,
		OfflinePeriod:     coll.OfflinePeriod,
		DeviceNodeMap:     make([]*device.NodeTemplate, 0),
	}
	cacheName := map[string]string{}
	dur := 0
	for _, v := range coll.DeviceNodeMap {
		if _, exist := cacheName[v.Type]; !exist {
			var name string
			name, err = dao.GuardDeviceTsl.GetNameByType(v.Type)
			if err != nil {
				return nil, err
			}
			cacheName[v.Type] = name
		}
		v.TypeName = cacheName[v.Type]
		node := copyNode(v)
		collParam.DeviceNodeMap = append(collParam.DeviceNodeMap, node)
		if strings.Contains(node.Duration, "ms") {
			dur += gconv.Int(node.Duration[:len(node.Duration)-2])
		}
	}
	if dur < 1000 {
		collParam.Duration = fmt.Sprintf("%vms", dur)
	} else {
		collParam.Duration = fmt.Sprintf("%vs", dur/1000)
	}
	sort.Slice(collParam.DeviceNodeMap, func(i, j int) bool {
		return collParam.DeviceNodeMap[i].Id < collParam.DeviceNodeMap[j].Id
	})

	return &collParam, nil
}

func copyNode(v *device.NodeTemplate) *device.NodeTemplate {
	return &device.NodeTemplate{
		Id:                 v.Id,
		Index:              v.Index,
		Name:               v.Name,
		Addr:               v.Addr,
		Type:               v.Type,
		TypeName:           v.TypeName,
		ChannelId:          v.ChannelId,
		LastCommRTC:        v.LastCommRTC,
		CommTotalCnt:       v.CommTotalCnt,
		CommSuccessCnt:     v.CommSuccessCnt,
		CurCommFailCnt:     v.CurCommFailCnt,
		CommStatus:         v.CommStatus,
		PluginType:         v.PluginType,
		Offset:             v.Offset,
		Status:             v.Status,
		Duration:           v.Duration,
		LuaSendTime:        v.LuaSendTime,
		DeviceSendTime:     v.DeviceSendTime,
		DeviceResponseTime: tools.SaveTwoDecimal(2, v.DeviceResponseTime),
		LuaAnalysisTime:    v.LuaAnalysisTime,
	}
}

// GetAllInterfaceInfo
// @Summary 获取所有的采集接口
// @Description 获取所有的采集接口
// @X-module  {"name":"guard"}
// @Tags collection,20221101NEW
// @Accept json
// @Product json
// @Param status query integer false "0 全部 1 启用； 2 停用；"
// @Success 200 {object} response.Response{data=[]define.InterfaceParamTemplate}  "成功返回"
// @Router /api/v1/guard/device/allInterface [GET]
func GetAllInterfaceInfo(data *define.Status) ([]*define.InterfaceParamTemplate, error) {
	param := make([]*define.InterfaceParamTemplate, 0)
	for _, v := range device.CollectInterfaceMap.Coll {
		if v == nil {
			continue
		}
		if data.Status == 0 || data.Status == v.Status {
			cnt := 0
			for _, template := range v.DeviceNodeMap {
				if template.CommStatus == "onLine" {
					cnt++
				}
			}
			param = append(param, &define.InterfaceParamTemplate{
				Id:                  v.Id,
				CollInterfaceName:   v.CollInterfaceName,
				CommInterfaceName:   v.CommInterfaceName,
				PollPeriod:          v.PollPeriod,
				OfflinePeriod:       v.OfflinePeriod,
				DeviceNodeCnt:       len(v.DeviceNodeMap),
				DeviceNodeOnlineCnt: cnt,
				Status:              v.Status,
			})
		}
	}
	sort.Slice(param, func(i, j int) bool {
		return param[i].Id > param[j].Id
	})
	return param, nil
}

// SendDirectDataToCollInterface
// @Summary 向采集接口发送透传数据
// @Description 向采集接口发送透传数据
// @X-module  {"name":"guard"}
// @Tags collection,20221101NEW
// @Accept json
// @Product json
// @Param data body define.ServiceInfo true "透传数据"
// @Success 200 {object} response.Response{data=define.ServiceInfoFormat}  "成功返回"
// @Router /api/v1/guard/device/interface/directData [POST]
func SendDirectDataToCollInterface(data *define.ServiceInfo) (*define.ServiceInfoFormat, error) {

	device.CollectInterfaceMap.Lock.Lock()
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	device.CollectInterfaceMap.Lock.Unlock()
	if !ok {
		return nil, fmt.Errorf("collInterface is not exist")
	}

	//去掉字符串中的空格
	data.DirectData = strings.ReplaceAll(data.DirectData, " ", "")
	if len(data.DirectData)%2 != 0 {
		return nil, fmt.Errorf("16进制数据格式不正确，需要偶数个数字")
	}

	reqData, _ := hex.DecodeString(data.DirectData)

	collection, err := dao.GuardCollection.GetById(data.CollId)
	if err != nil {
		return nil, err
	}

	req := device.CommunicationDirectDataReqTemplate{
		CollInterfaceName: collection.CollName,
		Data:              reqData,
	}

	service := &define.ServiceInfoFormat{}
	ack := coll.CommQueueManage.CommunicationManageAddDirectData(req)
	if ack.Status == true {
		service.Message = hex.EncodeToString(ack.Data)
	}
	return service, nil
}

// SetInterfaceStatus
// @Summary 启停采集接口
// @Description 启停采集接口
// @X-module  {"name":"guard"}
// @Tags collection,20221101NEW
// @Accept json
// @Product json
// @Param id formData integer true "通知设置ID"
// @Param status formData integer true " 0 停用；1 启用"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/interface/status [PUT]
func SetInterfaceStatus(data *define.SetInterfaceStatus) error {
	ok, err := dao.GuardCollection.CheckIsExist(data.Id)
	if err != nil {
		return nil
	}
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}
	inter, err := dao.GuardCollection.GetById(data.Id)
	if err != nil {
		return nil
	}
	if inter.Status == data.Status {
		return nil
	}
	inter.Status = data.Status
	return device.ModifyCollectInterface(inter)
}
