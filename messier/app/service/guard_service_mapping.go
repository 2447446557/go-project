package service

import (
	"messier/app/dao"
	"messier/app/iot/guard/device"
	modbusService "messier/app/iot/guard/service"
	"messier/app/model"
	"strconv"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

// GetServiceMappingList 获取服务映射列表
func GetServiceMappingList(serviceId int) ([]*model.GuardServiceMapping, error) {
	return dao.GuardServiceMapping.GetListByServiceId(serviceId)
}

// GetServiceMappingListWithInfo 获取服务映射列表（包含节点名称、字段名称和当前值）
func GetServiceMappingListWithInfo(serviceId int) ([]*model.GuardServiceMappingResp, error) {
	// 获取基础映射列表
	mappings, err := dao.GuardServiceMapping.GetListByServiceIdWithInfo(serviceId)
	if err != nil {
		return nil, err
	}

	// 填充额外信息
	for _, mapping := range mappings {
		// 获取设备节点信息
		node := &model.GuardCollectionNode{}
		err = dao.GuardCollectionNode.Where("id", mapping.NodeId).Scan(node)
		if err != nil || node == nil {
			mapping.NodeName = "未知节点"
			mapping.FieldName = "未知字段"
			mapping.Value = "0"
			continue
		}

		// 设置节点名称
		mapping.NodeName = node.Name

		// 获取采集组信息
		collId := gconv.Uint(node.CollId)
		coll := &model.GuardCollection{}
		err = dao.GuardCollection.Where("id", collId).Scan(coll)
		if err != nil || coll == nil {
			mapping.FieldName = "未知字段"
			mapping.Value = "0"
			continue
		}

		// 从设备数据缓存中获取字段名称和当前值
		for _, v := range device.CollectInterfaceMap.Coll {
			for _, d := range v.DeviceNodeMap {
				if d.Id == gconv.Uint(mapping.NodeId) {
					mapping.NodeName = d.Name
					mapping.CollId = int(v.Id)
					for _, p := range d.Properties {
						if p.Name == mapping.Field {
							mapping.FieldName = p.Explain
							// 获取最新的值
							if len(p.Value) > 0 {
								index := len(p.Value) - 1
								mapping.Value = p.Value[index].Value
							} else {
								mapping.Value = "0"
							}
							break
						}
					}
					break
				}
			}
		}
	}

	return mappings, nil
}

// AddServiceMapping 添加服务映射
func AddServiceMapping(mapping *model.GuardServiceMappingReq) (int64, error) {
	// 检查服务是否存在
	service, err := dao.GuardService.GetById(mapping.ServiceId)
	if err != nil {
		return 0, err
	}
	if service == nil {
		return 0, gerror.New("服务不存在")
	}

	// 检查 node 节点是否存在
	var node *device.NodeTemplate
	for _, coll := range device.CollectInterfaceMap.Coll {
		for _, v := range coll.DeviceNodeMap {
			if v.Id == mapping.NodeId {
				node = v
				break
			}
		}
	}
	if node == nil {
		return 0, gerror.New("节点不存在")
	}
	// 检查字段是否存在
	var prop *device.DeviceTSLPropertyTemplate
	for _, v := range node.Properties {
		if v.Name == mapping.Field {
			prop = &v
			break
		}
	}
	if prop == nil {
		return 0, gerror.New("字段不存在")
	}

	// 检查同一服务下是否已存在相同的寄存器地址
	existing, err := dao.GuardServiceMapping.GetByAddress(mapping.ServiceId, mapping.Address)
	if err != nil {
		return 0, err
	}
	if existing != nil {
		return 0, gerror.New("该寄存器地址已存在映射")
	}

	result, err := dao.GuardServiceMapping.Add(mapping)
	if err != nil {
		return 0, err
	}

	// 重启数据同步服务以重新加载配置
	dataSyncService := modbusService.GetDataSyncService()
	if dataSyncService != nil {
		err = dataSyncService.ReloadServices()
		if err != nil {
			glog.Errorf("重新加载数据同步服务配置失败: %v", err)
		}
	}

	return result, nil
}

// UpdateServiceMapping 更新服务映射
func UpdateServiceMapping(id int, mapping *model.GuardServiceMappingReq) (int64, error) {
	// 检查映射是否存在
	existing, err := dao.GuardServiceMapping.Where("id", id).One()
	if err != nil {
		return 0, err
	}
	if existing == nil {
		return 0, gerror.New("映射不存在")
	}

	// 检查是否修改了服务ID和地址，如果是则需要检查唯一性
	if gconv.Int(existing["service_id"]) != mapping.ServiceId || gconv.Int(existing["address"]) != mapping.Address {
		existingWithNewAddr, err := dao.GuardServiceMapping.GetByAddress(mapping.ServiceId, mapping.Address)
		if err != nil {
			return 0, err
		}
		if existingWithNewAddr != nil && existingWithNewAddr.Id != id {
			return 0, gerror.New("该寄存器地址已存在映射")
		}
	}

	// 校验服务ID是否存在
	service, err := dao.GuardService.GetById(mapping.ServiceId)
	if err != nil {
		return 0, err
	}
	if service == nil {
		return 0, gerror.New("服务不存在")
	}
	// 校验节点ID和字段是否存在
	// 检查 node 节点是否存在
	var node *device.NodeTemplate
	for _, coll := range device.CollectInterfaceMap.Coll {
		for _, v := range coll.DeviceNodeMap {
			if v.Id == mapping.NodeId {
				node = v
				break
			}
		}
	}
	if node == nil {
		return 0, gerror.New("节点不存在")
	}
	// 检查字段是否存在
	var prop *device.DeviceTSLPropertyTemplate
	for _, v := range node.Properties {
		if v.Name == mapping.Field {
			prop = &v
			break
		}
	}
	if prop == nil {
		return 0, gerror.New("字段不存在")
	}

	result, err := dao.GuardServiceMapping.Update(mapping)
	if err != nil {
		return 0, err
	}

	// 重启数据同步服务以重新加载配置
	dataSyncService := modbusService.GetDataSyncService()
	if dataSyncService != nil {
		err = dataSyncService.ReloadServices()
		if err != nil {
			glog.Errorf("重新加载数据同步服务配置失败: %v", err)
		}
	}

	return result, nil
}

// DeleteServiceMapping 删除服务映射
func DeleteServiceMapping(id int) (int64, error) {
	result, err := dao.GuardServiceMapping.Delete(id)
	if err != nil {
		return 0, err
	}

	// 重启数据同步服务以重新加载配置
	dataSyncService := modbusService.GetDataSyncService()
	if dataSyncService != nil {
		err = dataSyncService.ReloadServices()
		if err != nil {
			glog.Errorf("重新加载数据同步服务配置失败: %v", err)
		}
	}

	return result, nil
}

// DeleteServiceMappingByServiceId 根据服务ID删除映射
func DeleteServiceMappingByServiceId(serviceId int) (int64, error) {
	result, err := dao.GuardServiceMapping.DeleteByServiceId(serviceId)
	if err != nil {
		return 0, err
	}

	// 重启数据同步服务以重新加载配置
	dataSyncService := modbusService.GetDataSyncService()
	if dataSyncService != nil {
		err = dataSyncService.ReloadServices()
		if err != nil {
			glog.Errorf("重新加载数据同步服务配置失败: %v", err)
		}
	}

	return result, nil
}

// GetModbusRegisterData 获取Modbus寄存器数据
func GetModbusRegisterData(serviceId int) ([]g.Map, error) {
	// 获取服务映射列表
	mappings, err := dao.GuardServiceMapping.GetListByServiceId(serviceId)
	if err != nil {
		return nil, err
	}

	// 构造返回数据
	result := make([]g.Map, 0, len(mappings))

	for _, mapping := range mappings {
		// 获取设备节点信息
		node := &model.GuardCollectionNode{}
		err = dao.GuardCollectionNode.Where("id", mapping.NodeId).Scan(node)
		if err != nil {
			return nil, err
		}
		if node == nil {
			return nil, gerror.New("设备节点不存在")
		}

		// 获取采集组信息
		collId := gconv.Uint(node.CollId)
		coll := &model.GuardCollection{}
		err = dao.GuardCollection.Where("id", collId).Scan(coll)
		if err != nil {
			return nil, err
		}

		// 从设备数据中获取实际值
		value := "0" // 默认值

		// 检查设备节点是否在缓存中
		if coll, ok := device.CollectInterfaceMap.Coll[collId]; ok {
			// 获取设备地址和偏移量

			// 查找设备节点
			for _, d := range coll.DeviceNodeMap {
				if d.Id == uint(node.Id) {
					// 查找指定字段
					for _, p := range d.Properties {
						if p.Name == mapping.Field {
							// 获取最新的值
							if len(p.Value) > 0 {
								index := len(p.Value) - 1
								value = gconv.String(p.Value[index].Value)
							}
							break
						}
					}
					break
				}
			}
		}

		result = append(result, g.Map{
			"address":  mapping.Address,
			"collName": coll.CollName,
			"nodeName": node.Name,
			"nodeId":   mapping.NodeId,
			"field":    mapping.Field,
			"value":    value,
		})
	}

	return result, nil
}

// SetModbusRegister 设置Modbus寄存器值
func SetModbusRegister(serviceId int, address uint16, value interface{}) error {
	// 获取服务信息
	serviceInfo, err := dao.GuardService.GetById(serviceId)
	if err != nil {
		return err
	}
	if serviceInfo == nil {
		return gerror.New("服务不存在")
	}

	// 检查服务类型
	if serviceInfo.Type != "modbusTcp" {
		return gerror.New("非ModbusTCP服务")
	}

	// 获取服务映射
	mapping, err := dao.GuardServiceMapping.GetByAddress(serviceId, int(address))
	if err != nil {
		return err
	}
	if mapping == nil || mapping.Id > 0 {
		return gerror.New("该寄存器地址未配置映射")
	}

	// 获取设备节点信息
	node, err := dao.GuardCollectionNode.Where("id", mapping.NodeId).One()
	if err != nil {
		return err
	}
	if node == nil {
		return gerror.New("设备节点不存在")
	}

	// 获取采集组信息
	collId := gconv.Uint(node["coll_id"])

	// 检查设备节点是否在缓存中
	collInterface, ok := device.CollectInterfaceMap.Coll[collId]
	if !ok {
		return gerror.New("设备采集组未在线")
	}

	// 获取设备地址和偏移量
	addr := gconv.String(node["addr"])
	offset := gconv.String(node["offset"])

	// 查找设备节点
	var deviceNode *device.NodeTemplate
	for _, d := range collInterface.DeviceNodeMap {
		if d.Addr == addr && d.Offset == offset {
			deviceNode = d
			break
		}
	}

	if deviceNode == nil {
		return gerror.New("设备节点未在线")
	}

	// 同时更新Modbus寄存器值
	registers := modbusService.GetModbusRegisters(serviceInfo.Port)
	if registers != nil {
		// 根据值类型设置不同类型的寄存器
		switch v := value.(type) {
		case bool:
			registers.SetCoil(address, v)
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			registers.SetHoldingRegister(address, uint16(gconv.Uint(v)))
		case float32, float64:
			// 对于浮点数，可以考虑转换为整数存储
			registers.SetHoldingRegister(address, uint16(gconv.Uint(v)))
		case string:
			// 尝试将字符串转换为数值
			if val, err := strconv.ParseUint(v, 10, 16); err == nil {
				registers.SetHoldingRegister(address, uint16(val))
			} else if val, err := strconv.ParseBool(v); err == nil {
				registers.SetCoil(address, val)
			} else {
				// 如果无法转换，默认设置为0
				registers.SetHoldingRegister(address, 0)
			}
		default:
			// 对于其他类型，默认设置为0
			registers.SetHoldingRegister(address, 0)
		}
	}

	return nil
}
