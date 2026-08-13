package service

import (
	"messier/app/dao"
	"messier/app/iot/guard/device"
	modbusService "messier/app/iot/guard/service"
	"messier/app/model"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/os/glog"
)

// GetControlMappingList 获取控制映射列表
func GetControlMappingList(serviceId int) ([]*model.GuardControlMapping, error) {
	return dao.GuardControlMapping.GetListByServiceId(serviceId)
}

// AddControlMapping 添加控制映射
func AddControlMapping(mapping *model.GuardControlMappingAddReq) (int64, error) {
	// 检查服务是否存在
	svc, err := dao.GuardService.GetById(mapping.ServiceId)
	if err != nil {
		return 0, err
	}
	if svc == nil {
		return 0, gerror.New("服务不存在")
	}

	// 检查控制地址范围（30000-39999）
	if mapping.Address < 30000 || mapping.Address >= 40000 {
		return 0, gerror.New("控制地址必须在30000-39999范围内")
	}

	// 检查 node 节点是否存在
	var node *device.NodeTemplate
	for _, coll := range device.CollectInterfaceMap.Coll {
		for _, v := range coll.DeviceNodeMap {
			if v.Id == uint(mapping.NodeId) {
				node = v
				break
			}
		}
	}
	if node == nil {
		return 0, gerror.New("节点不存在")
	}

	// 检查同一服务下是否已存在相同的控制地址
	existing, err := dao.GuardControlMapping.GetByAddressAndType(mapping.ServiceId, mapping.Address, mapping.Type)
	if err != nil {
		return 0, err
	}
	if len(existing) > 0 {
		for _, v := range existing {
			if v.Field == mapping.Field {
				return 0, gerror.New("该控制地址已存在映射")
			}
		}
	}

	result, err := dao.GuardControlMapping.Add(mapping)
	if err != nil {
		return 0, err
	}

	// 清除相关缓存
	dataSyncService := modbusService.GetDataSyncService()
	dataSyncService.ClearControlMappingCacheByService(mapping.ServiceId)

	glog.Infof("添加控制映射成功 [服务ID:%d, 地址:%d, 字段:%s]", mapping.ServiceId, mapping.Address, mapping.Field)
	return result, nil
}

// UpdateControlMapping 更新控制映射
func UpdateControlMapping(id int, mapping *model.GuardControlMappingModifyReq) (int64, error) {
	// 检查映射是否存在
	existing, err := dao.GuardControlMapping.GetById(id)
	if err != nil {
		return 0, err
	}
	if existing == nil {
		return 0, gerror.New("映射不存在")
	}

	// 检查控制地址范围（30000-39999）
	if mapping.Address < 30000 || mapping.Address >= 40000 {
		return 0, gerror.New("控制地址必须在30000-39999范围内")
	}

	// 检查是否修改了服务ID和地址，如果是则需要检查唯一性
	if existing.ServiceId != mapping.ServiceId || existing.Address != mapping.Address {
		existingWithNewAddr, err := dao.GuardControlMapping.GetByAddressAndType(mapping.ServiceId, mapping.Address, mapping.Type)
		if err != nil {
			return 0, err
		}
		for _, v := range existingWithNewAddr {
			if v.Type == mapping.Type && v.Field == mapping.Field && v.Id != id {
				return 0, gerror.New("该控制地址已存在映射")
			}
		}
	}

	// 校验服务ID是否存在
	svc, err := dao.GuardService.GetById(mapping.ServiceId)
	if err != nil {
		return 0, err
	}
	if svc == nil {
		return 0, gerror.New("服务不存在")
	}

	// 校验节点ID是否存在
	var node *device.NodeTemplate
	for _, coll := range device.CollectInterfaceMap.Coll {
		for _, v := range coll.DeviceNodeMap {
			if v.Id == uint(mapping.NodeId) {
				node = v
				break
			}
		}
	}
	if node == nil {
		return 0, gerror.New("节点不存在")
	}

	result, err := dao.GuardControlMapping.Update(mapping)
	if err != nil {
		return 0, err
	}

	// 清除相关缓存
	dataSyncService := modbusService.GetDataSyncService()
	dataSyncService.ClearControlMappingCacheByService(mapping.ServiceId)

	glog.Infof("更新控制映射成功 [ID:%d, 服务ID:%d, 地址:%d]", id, mapping.ServiceId, mapping.Address)
	return result, nil
}

// DeleteControlMapping 删除控制映射
func DeleteControlMapping(id int) (int64, error) {
	// 先获取映射信息，用于清除缓存
	mapping, err := dao.GuardControlMapping.GetById(id)
	if err != nil {
		return 0, err
	}

	result, err := dao.GuardControlMapping.Delete(id)
	if err != nil {
		return 0, err
	}

	// 清除相关缓存
	if mapping != nil {
		dataSyncService := modbusService.GetDataSyncService()
		dataSyncService.ClearControlMappingCacheByService(mapping.ServiceId)
	}

	glog.Infof("删除控制映射成功 [ID:%d]", id)
	return result, nil
}

// DeleteControlMappingByServiceId 根据服务ID删除控制映射
func DeleteControlMappingByServiceId(serviceId int) (int64, error) {
	result, err := dao.GuardControlMapping.DeleteByServiceId(serviceId)
	if err != nil {
		return 0, err
	}

	// 清除相关缓存
	dataSyncService := modbusService.GetDataSyncService()
	dataSyncService.ClearControlMappingCacheByService(serviceId)

	glog.Infof("删除服务控制映射成功 [服务ID:%d]", serviceId)
	return result, nil
}

// SetControlMappingStatus 设置控制映射状态
func SetControlMappingStatus(id, status int) (int64, error) {
	// 检查映射是否存在
	existing, err := dao.GuardControlMapping.GetById(id)
	if err != nil {
		return 0, err
	}
	if existing == nil {
		return 0, gerror.New("映射不存在")
	}

	result, err := dao.GuardControlMapping.UpdateStatus(id, status)
	if err != nil {
		return 0, err
	}

	// 清除相关缓存
	dataSyncService := modbusService.GetDataSyncService()
	dataSyncService.ClearControlMappingCacheByService(existing.ServiceId)

	glog.Infof("设置控制映射状态成功 [ID:%d, 状态:%d]", id, status)
	return result, nil
}

// GetControlMappingById 根据ID获取控制映射
func GetControlMappingById(id int) (*model.GuardControlMapping, error) {
	mapping, err := dao.GuardControlMapping.GetById(id)
	if err != nil {
		return nil, err
	}
	if mapping == nil {
		return nil, gerror.New("控制映射不存在")
	}
	return mapping, nil
}

// SelectControlMappingListByPage 分页查询控制映射列表
func SelectControlMappingListByPage(req *model.GuardControlMappingSearchReq) (total, page int, list []*model.GuardControlMapping, err error) {
	return dao.GuardControlMapping.SelectListByPage(req)
}
