package service

import (
	"context"
	"fmt"
	"github.com/gogf/gf/os/glog"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/iot/guard/device"
	"messier/app/model"
	"sort"

	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/util/gconv"
)

// AddNode
// @Summary 新增采集接口的设备节点
// @Description 新增采集接口的设备节点
// @X-module  {"name":"guard"}
// @Tags collection,node,20221101NEW
// @Accept json
// @Product json
// @Param data body model.TslNode true "采集接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/node [POST]
func AddNode(data *model.TslNode) error {
	coll, err := dao.GuardCollection.GetById(data.CollId)
	if err != nil {
		return err
	}
	for _, v := range device.CollectInterfaceMap.Coll {
		for _, d := range v.DeviceNodeMap {
			if data.DName == d.Name {
				return fmt.Errorf("设备名称已经存在")
			}
			if data.DChannel == d.ChannelId {
				return fmt.Errorf("channel 已存在")
			}
			// 相同的通讯接口下，地址不可重复
			if data.DAddr == d.Addr && coll.CommName == v.CommInterfaceName && data.PluginType == d.Addr && data.Offset == d.Offset {
				return fmt.Errorf("地址已存在")
			}
		}
	}

	return g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		ok, e := dao.GuardCollection.CheckIsExist(data.CollId)
		if e != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("采集接口名称不存在")
		}
		device.CollectInterfaceMap.Lock.Lock()
		curColl, exist := device.CollectInterfaceMap.Coll[data.CollId]
		device.CollectInterfaceMap.Lock.Unlock()
		if !exist {
			return fmt.Errorf("采集接口名称不存在")
		}
		id, e := dao.GuardCollectionNode.CreateAndGetId(data)
		if e != nil {
			return e
		}
		e = dao.ReportNode.AppendNewDeviceId(id, tx)
		if e != nil {
			return e
		}
		curColl.AddDeviceNode(id, data.DName, data.DType, data.DAddr, data.DChannel, data.PluginType, data.Offset)

		return nil
	})

}

// ModifyNode
// @Summary 修改单个采集接口的设备节点
// @Description 修改单个采集接口的设备节点
// @X-module  {"name":"guard"}
// @Tags collection,node,20221101NEW
// @Accept json
// @Product json
// @Param data body model.ModifyTslNode true "采集接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/node [PUT]
func ModifyNode(data *model.ModifyTslNode) error {
	ok, err := dao.GuardCollection.CheckIsExist(data.CollId)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	ok, err = dao.GuardCollectionNode.CheckIsExist(data.Id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("采集节点不存在")
	}
	device.CollectInterfaceMap.Lock.Lock()
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	device.CollectInterfaceMap.Lock.Unlock()
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	for key, v := range coll.DeviceNodeMap {
		if v.Id == data.Id {
			v.Type = data.DType
			v.Addr = data.DAddr
			v.Name = data.DName
			v.ChannelId = data.DChannel
			v.Offset = data.Offset
			if key != data.DName {
				coll.DeviceNodeMap[data.DName] = v
				delete(coll.DeviceNodeMap, key)
			}
			return dao.GuardCollectionNode.Modify(data)
		}
	}
	return fmt.Errorf("设备节点不存在")
}

// ModifyNodes
// @Summary 批量修改采集接口的设备节点
// @Description 批量修改采集接口的设备节点
// @X-module  {"name":"guard"}
// @Tags collection,node,20221101NEW
// @Accept json
// @Product json
// @Param data body define.ModifyNodes true "采集接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/nodes [PUT]
func ModifyNodes(data *define.ModifyNodes) error {
	ok, err := dao.GuardCollection.CheckIsExist(data.CollId)
	if err != nil {
		return nil
	}
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	device.CollectInterfaceMap.Lock.Lock()
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	device.CollectInterfaceMap.Lock.Unlock()
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	var mName = map[string]struct{}{}
	for _, s := range data.Name {
		mName[s] = struct{}{}
	}

	for _, d := range coll.DeviceNodeMap {
		if _, exist := mName[d.Name]; exist {
			d.Type = data.DType
		}
	}
	return dao.GuardCollectionNode.ModifyMultiType(data.CollId, data.Name, data.DType)
}

// GetNode
// @Summary 获取采集接口设备节点的详情
// @Description 获取采集接口设备节点的详情
// @X-module  {"name":"guard"}
// @Tags collection,node,20221101NEW
// @Accept json
// @Product json
// @Param collId query uint true "采集接口ID"
// @Param addr query string true "采集接口地址"
// @Success 200 {object} response.Response{data=device.NodeTemplate}  "成功返回"
// @Router /api/v1/guard/device/nodes [GET]
func GetNode(data *define.GetNode) (*device.NodeTemplate, error) {

	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	if !ok {
		return nil, fmt.Errorf("采集接口不存在")
	}

	for _, n := range coll.DeviceNodeMap {
		if n.Addr == data.Addr {
			return coll.GetDeviceNode(data.Addr), nil
		}
	}
	return nil, fmt.Errorf("当前采集接口下的设备不存在")
}

// DeleteNode
// @Summary 批量删除采集接口的设备节点
// @Description 批量删除采集接口的设备节点
// @X-module  {"name":"guard"}
// @Tags collection,node,20221101NEW
// @Accept json
// @Product json
// @Param data body define.DeleteNodes true "采集接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/node [DELETE]
func DeleteNode(data *define.DeleteNodes) error {
	ok, err := dao.GuardCollection.CheckIsExist(data.CollId)
	if err != nil {
		return nil
	}
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	device.CollectInterfaceMap.Lock.Lock()
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	device.CollectInterfaceMap.Lock.Unlock()
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	var mName = map[string]struct{}{}
	for _, s := range data.DName {
		mName[s] = struct{}{}
	}
	var delNodes []uint
	for _, d := range coll.DeviceNodeMap {
		if _, exist := mName[d.Name]; exist {
			coll.DeleteDeviceNode(d.Name)
			delNodes = append(delNodes, d.Id)
		}
	}
	return g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		err = dao.GuardCollectionNode.DeleteMultiNode(data.CollId, data.DName, tx)
		if err != nil {
			return err
		}

		return dao.ReportNode.RemoveNode(delNodes, tx)
	})

}

// GetNodeVariableFromCache
// @Summary 获取采集接口设备节点的变量
// @Description 获取采集接口设备节点的变量
// @X-module  {"name":"guard"}
// @Tags collection,node,20221101NEW
// @Accept json
// @Product json
// @Param collInterfaceName query string true "采集接口名称"
// @Param addr query string true "采集接口地址"
// @Success 200 {object} response.Response{data=[]define.VariableTemplate}  "成功返回"
// @Router /api/v1/guard/device/nodeVariable [GET]
func GetNodeVariableFromCache(data *define.GetNodeVariableFromCache) ([]*define.VariableTemplate, error) {
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	if !ok {
		return nil, fmt.Errorf("采集接口不存在")
	}

	variableData := make([]*define.VariableTemplate, 0)
	for _, d := range coll.DeviceNodeMap {
		if (data.Id > 0 && d.Id == data.Id) || (data.Id == 0 && data.Addr == d.Addr && data.Offset == d.Offset) {
			index := 0
			for n, p := range d.Properties {
				variable := &define.VariableTemplate{}
				variable.Name = p.Name
				variable.Label = p.Explain
				if p.Type == device.PropertyTypeUInt32 {
					variable.Type = "uint32"
				} else if p.Type == device.PropertyTypeInt32 {
					variable.Type = "int32"
				} else if p.Type == device.PropertyTypeDouble {
					variable.Type = "double"
				} else if p.Type == device.PropertyTypeString {
					variable.Type = "string"
				}
				// 取出切片中最后一个值
				if len(p.Value) > 0 {
					index = len(p.Value) - 1
					variable.Index = n
					variable.Value = p.Value[index].Value
					variable.Explain = p.Value[index].Explain
					variable.TimeStamp = p.Value[index].TimeStamp
				} else {
					variable.Value = ""
					variable.Explain = ""
					variable.TimeStamp = ""
				}

				if len(p.VerifyParams) > 0 {
					variable.HasVerify = true
				}
				variableData = append(variableData, variable)
			}
		}
	}
	sort.Slice(variableData, func(i, j int) bool {
		return variableData[i].Index < variableData[j].Index
	})
	return variableData, nil
}

// GetNodeHistoryVariableFromCache
// @Summary 获取采集接口设备节点的变量历史值
// @Description 获取采集接口设备节点变量历史值
// @X-module  {"name":"guard"}
// @Tags collection,node,20221101NEW
// @Accept json
// @Product json
// @Param collInterfaceName query string true "采集接口名称"
// @Param addr query string true "采集接口地址"
// @Success 200 {object} response.Response{data=[]define.VariableTemplate}  "成功返回"
// @Router /api/v1/guard/device/nodeHistoryVariable [GET]
func GetNodeHistoryVariableFromCache(data *define.GetNodeHistoryVariableFromCache) ([]device.DeviceTSLPropertyValueTemplate, error) {
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	if !ok {
		return nil, fmt.Errorf("采集接口不存在")
	}

	ret := make([]device.DeviceTSLPropertyValueTemplate, 0)
	for _, d := range coll.DeviceNodeMap {
		if d.Addr == data.Addr {
			for _, v := range d.Properties {
				if v.Name == data.VariableName {
					ret = append(ret, v.Value...)
				}
			}
		}
	}
	return ret, nil
}

// GetNodeReadVariable
// @Summary 获取采集接口设备节点的实时值
// @Description 获取采集接口设备节点的实时值
// @X-module  {"name":"guard"}
// @Tags collection,node,20221101NEW
// @Accept json
// @Product json
// @Param collInterfaceName query string true "采集接口名称"
// @Param addr query string true "采集接口地址"
// @Success 200 {object} response.Response{data=[]define.VariableTemplate}  "成功返回"
// @Router /api/v1/guard/device/nodeRealVariable [GET]
func GetNodeReadVariable(data *define.GetNodeReadVariable) ([]*define.VariableTemplate, error) {

	//查找设备是否存在
	device.CollectInterfaceMap.Lock.Lock()
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	device.CollectInterfaceMap.Lock.Unlock()
	if !ok {
		return nil, fmt.Errorf("采集接口不存在")
	}

	nodeType := ""
	for _, v := range coll.DeviceNodeMap {
		if v.Addr == data.Addr {
			nodeType = v.Type
			break
		}
	}
	if nodeType == "" {
		return nil, fmt.Errorf("采集接口的通讯接口不存在")
	}

	//发送命令到响应的采集接口
	cmd := device.CommunicationCmdTemplate{}
	cmd.CollInterfaceName = data.CollInterfaceName
	cmd.DeviceName = coll.DeviceNodeMap[nodeType].Name
	cmd.FunName = "GetRealVariables"
	cmd.FunPara = ""
	cmdRX := coll.CommQueueManage.CommunicationManageAddEmergency(cmd)
	if !cmdRX.Status {
		return nil, fmt.Errorf("设备节点通讯失败")
	}
	ret := make([]*define.VariableTemplate, 0)
	index := 0
	for _, v := range coll.DeviceNodeMap[nodeType].Properties {
		variable := &define.VariableTemplate{}
		//variable.Index = v.Index
		variable.Name = v.Name
		variable.Label = v.Explain
		// 取出切片中最后一个值
		if len(v.Value) > 0 {
			index = len(v.Value) - 1
			variable.Value = v.Value[index].Value
			variable.Explain = v.Value[index].Explain
			variable.TimeStamp = v.Value[index].TimeStamp
		} else {
			variable.Value = ""
			variable.Explain = ""
			variable.TimeStamp = ""
		}
		variable.Type = gconv.String(v.Type)
		ret = append(ret, variable)
	}
	return ret, nil
}

func ModifyNodeStatus(data *model.ModifyTslNodeStatus) error {
	var nodes []*model.GuardCollectionNode

	err := g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		ok, err := dao.GuardCollection.CheckIsExist(data.CollId)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("采集接口不存在")
		}

		nodes, err = dao.GuardCollectionNode.GetAllNodeByIds(data.Ids)
		if err != nil {
			return err
		}

		err = dao.GuardCollectionNode.ModifyStatus(data.Ids, data.Status)
		if err != nil {
			glog.Errorf("modify node status to guard collection failed,err:%v", err)
			return fmt.Errorf("数据库错误")
		}

		return nil
	})

	if err != nil {
		return err
	}

	if len(nodes) != len(data.Ids) {
		return gerror.New("部分设备节点不存在")
	}
	device.CollectInterfaceMap.Lock.Lock()
	coll, ok := device.CollectInterfaceMap.Coll[data.CollId]
	device.CollectInterfaceMap.Lock.Unlock()
	if !ok {
		return fmt.Errorf("采集接口不存在")
	}

	for _, v := range nodes {
		if node, ok := coll.DeviceNodeMap[v.Name]; ok {
			node.Status = data.Status
		}
	}

	return nil
}
