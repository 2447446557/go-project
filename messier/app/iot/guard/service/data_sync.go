package service

import (
	"context"
	"fmt"
	"math"
	"messier/app/dao"
	"messier/app/iot/guard/device"
	"messier/app/model"
	"messier/app/util/zcache"
	"strconv"
	"strings"
	"sync"
	"time"

	"messier/app/util/common"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

// DataSyncService 数据同步服务
type DataSyncService struct {
	ctx      context.Context
	cancel   context.CancelFunc
	running  bool
	mutex    sync.RWMutex
	services map[int]*ServiceInfo
}

// ServiceInfo 服务信息
type ServiceInfo struct {
	ServiceId  int
	Port       int
	Type       string
	Mappings   []*model.GuardServiceMapping
	Registers  *ModbusRegisters
	LastUpdate time.Time
}

var (
	dataSyncService *DataSyncService
	dataSyncOnce    sync.Once
)

// 缓存相关常量
const (
	GuardControlMappingTag = "guardControlMapping_"
	GuardControlMappingKey = "guard_control_mapping_"
	CacheExpiration        = 1 * time.Minute // 缓存1分钟
)

// GetDataSyncService 获取数据同步服务实例
func GetDataSyncService() *DataSyncService {
	dataSyncOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		dataSyncService = &DataSyncService{
			ctx:      ctx,
			cancel:   cancel,
			running:  false,
			services: make(map[int]*ServiceInfo),
		}
	})
	return dataSyncService
}

// getControlMappingFromCache 从缓存获取控制映射
func (d *DataSyncService) getControlMappingFromCache(serviceId, address int) ([]*model.GuardControlMapping, error) {
	cache := zcache.Cache.New()
	cacheKey := fmt.Sprintf("%s%d_%d", GuardControlMappingKey, serviceId, address)

	// 尝试从缓存获取
	cachedData := cache.Get(cacheKey)
	if cachedData != nil {
		if mappings, ok := cachedData.([]*model.GuardControlMapping); ok {
			glog.Debugf("从缓存获取控制映射 [服务ID:%d, 地址:%d]", serviceId, address)
			return mappings, nil
		}
	}

	// 缓存未命中，从数据库获取
	mappings, err := dao.GuardControlMapping.GetByAddress(serviceId, address)
	if err != nil {
		return nil, err
	}

	// 将数据存入缓存
	if len(mappings) > 0 {
		cache.Set(cacheKey, mappings, CacheExpiration, GuardControlMappingTag+strconv.Itoa(serviceId))
		glog.Debugf("控制映射已缓存 [服务ID:%d, 地址:%d, 数量:%d]", serviceId, address, len(mappings))
	}

	return mappings, nil
}

// clearControlMappingCacheByService 根据服务ID清除控制映射缓存
func (d *DataSyncService) clearControlMappingCacheByService(serviceId int) {
	cache := zcache.Cache.New()
	cache.RemoveByTag(GuardControlMappingTag + strconv.Itoa(serviceId))
}

// ClearControlMappingCacheByService 根据服务ID清除控制映射缓存（公开方法）
func (d *DataSyncService) ClearControlMappingCacheByService(serviceId int) {
	d.clearControlMappingCacheByService(serviceId)
}

// Start 启动数据同步服务
func (d *DataSyncService) Start() error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if d.running {
		return nil
	}

	err := d.loadServices()
	if err != nil {
		return err
	}

	d.running = true
	go d.syncWorker()

	glog.Info("数据同步服务启动成功")
	return nil
}

// Stop 停止数据同步服务
func (d *DataSyncService) Stop() {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.running {
		return
	}

	d.running = false
	d.cancel()
	d.services = make(map[int]*ServiceInfo)
}

// loadServices 加载所有启用的服务
func (d *DataSyncService) loadServices() error {
	services, err := dao.GuardService.GetByStatus(1)
	if err != nil {
		return err
	}

	for _, svc := range services {
		if svc.Type == "modbusTcp" {
			mappings, err := dao.GuardServiceMapping.GetListByServiceId(svc.Id)
			if err != nil {
				glog.Errorf("获取服务映射失败 [服务ID:%d]: %v", svc.Id, err)
				continue
			}

			registers := GetModbusRegisters(svc.Port)
			if registers == nil {
				glog.Errorf("获取Modbus寄存器失败 [端口:%d]", svc.Port)
				continue
			}

			serviceInfo := &ServiceInfo{
				ServiceId:  svc.Id,
				Port:       svc.Port,
				Type:       svc.Type,
				Mappings:   mappings,
				Registers:  registers,
				LastUpdate: time.Now(),
			}

			d.services[svc.Id] = serviceInfo
			glog.Infof("加载服务映射 [服务ID:%d, 端口:%d, 映射数:%d]", svc.Id, svc.Port, len(mappings))
		}
	}

	return nil
}

// syncWorker 数据同步工作协程
func (d *DataSyncService) syncWorker() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			d.syncAllData()
		}
	}
}

// syncAllData 同步所有数据
func (d *DataSyncService) syncAllData() {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	for _, serviceInfo := range d.services {
		for _, mapping := range serviceInfo.Mappings {
			value := d.getDeviceValue(gconv.Uint(mapping.NodeId), mapping.Field)
			if value != nil {
				d.writeToModbusRegister(serviceInfo, mapping, value)
			}
		}
	}
}

// getDeviceValue 获取设备值
func (d *DataSyncService) getDeviceValue(nodeId uint, field string) interface{} {
	device.CollectInterfaceMap.Lock.RLock()
	defer device.CollectInterfaceMap.Lock.RUnlock()

	for _, coll := range device.CollectInterfaceMap.Coll {
		for _, node := range coll.DeviceNodeMap {
			if node.Id == nodeId {
				for _, prop := range node.Properties {
					if prop.Name == field && len(prop.Value) > 0 {
						// 这里变比处理一下
						value := prop.Value[len(prop.Value)-1].Value
						ctV := 1.0
						if prop.Ct != "" {
							ct := strings.Split(prop.Ct, "/")
							if len(ct) == 2 {
								ct1, _ := strconv.ParseFloat(ct[0], 64)
								ct2, _ := strconv.ParseFloat(ct[1], 64)
								ctV = ct2 / ct1
							}
						}
						switch value.(type) {
						case float64:
							// 处理浮点数精度问题，使用math.Round进行四舍五入
							rawValue := gconv.Float64(value) * ctV
							// 统一使用4位小数精度，避免浮点数精度问题
							value = math.Round(rawValue*10000) / 10000
						default:
							value = gconv.Int32(value) * gconv.Int32(ctV)
						}
						return value
					}
				}
				break
			}
		}
	}
	return nil
}

// writeToModbusRegister 写入Modbus寄存器
func (d *DataSyncService) writeToModbusRegister(serviceInfo *ServiceInfo, mapping *model.GuardServiceMapping, value interface{}) {
	if serviceInfo.Registers == nil {
		return
	}

	address := uint16(mapping.Address)

	switch v := value.(type) {
	case bool:
		serviceInfo.Registers.SetCoil(address, v)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		serviceInfo.Registers.SetHoldingRegister(address, uint16(gconv.Uint(v)))
	case float32, float64:
		serviceInfo.Registers.SetHoldingRegister(address, uint16(gconv.Uint(v)))
	case string:
		if val, err := strconv.ParseUint(v, 10, 16); err == nil {
			serviceInfo.Registers.SetHoldingRegister(address, uint16(val))
		} else if val, err := strconv.ParseBool(v); err == nil {
			serviceInfo.Registers.SetCoil(address, val)
		} else {
			serviceInfo.Registers.SetHoldingRegister(address, 0)
		}
	default:
		serviceInfo.Registers.SetHoldingRegister(address, 0)
	}

	serviceInfo.LastUpdate = time.Now()
	glog.Debugf("同步数据到Modbus寄存器 [服务ID:%d, 地址:%d, 值:%v]", serviceInfo.ServiceId, address, value)
}

// Restart 重启数据同步服务
func (d *DataSyncService) Restart() error {
	glog.Info("正在重启数据同步服务...")

	// 停止服务
	d.Stop()

	// 等待一段时间确保完全停止
	time.Sleep(1 * time.Second)

	// 重新启动服务
	err := d.Start()
	if err != nil {
		glog.Errorf("重启数据同步服务失败: %v", err)
		return err
	}

	glog.Info("数据同步服务重启成功")
	return nil
}

// ReloadServices 重新加载服务配置
func (d *DataSyncService) ReloadServices() error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.running {
		return nil
	}

	// 清空现有服务
	d.services = make(map[int]*ServiceInfo)

	// 重新加载服务
	err := d.loadServices()
	if err != nil {
		glog.Errorf("重新加载服务配置失败: %v", err)
		return err
	}

	glog.Info("服务配置重新加载成功")
	return nil
}

// GetServiceStatus 获取服务状态
func (d *DataSyncService) GetServiceStatus() g.Map {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	status := g.Map{
		"running":  d.running,
		"services": make([]g.Map, 0),
	}

	for serviceId, serviceInfo := range d.services {
		status["services"] = append(status["services"].([]g.Map), g.Map{
			"serviceId":    serviceId,
			"port":         serviceInfo.Port,
			"type":         serviceInfo.Type,
			"mappingCount": len(serviceInfo.Mappings),
			"lastUpdate":   serviceInfo.LastUpdate.Format("2006-01-02 15:04:05"),
		})
	}

	return status
}

// processControlCommand 处理控制指令
func (d *DataSyncService) processControlCommand(serviceId int, addr uint16, value uint16) error {
	// 根据serviceId,addr和value获取nodeId,命令cmd和命令value
	// 待优化，如果input类型，不考虑value
	// 如果是 switch、btn类型，需要考虑value和want

	//  根据serviceId,addr获取一组nodeId,命令cmd（优先从缓存获取）
	mappings, err := d.getControlMappingFromCache(serviceId, int(addr))
	if err != nil {
		glog.Errorf("获取服务映射失败 [服务ID:%d, 地址:%d]: %v", serviceId, addr, err)
		return err
	}

	var mapping *model.GuardControlMapping
	for _, v := range mappings {
		if v.Type == "input" {
			mapping = v
			break
		} else if v.Type == "switch" || v.Type == "btn" {
			if gconv.Uint16(v.Want) == value {
				mapping = v
				break
			}
		}
	}

	if mapping == nil {
		glog.Warningf("未找到控制映射 [服务ID:%d, 地址:%d]", serviceId, addr)
		return nil
	}

	// 检查映射状态
	if mapping.Status != 1 {
		glog.Warningf("控制映射已停用 [服务ID:%d, 地址:%d, 映射ID:%d]", serviceId, addr, mapping.Id)
		return nil
	}

	glog.Infof("控制指令解析完成 [节点ID:%d, 命令:%+v, 命令值:%v]", mapping.NodeId, mapping.Cmd, value)
outer:
	for _, template := range device.CollectInterfaceMap.Coll {
		for _, nodeTemplate := range template.DeviceNodeMap {
			if nodeTemplate.Id == uint(mapping.NodeId) {
				ok := false
				data := &common.Control{
					ChannelId: nodeTemplate.ChannelId,
					RecordId:  strconv.Itoa(mapping.Id),
					Param:     []*common.Param{{Command: mapping.Cmd, Value: fmt.Sprintf("%v", value)}},
				}
				glog.Infof("控制指令发送 [节点ID:%d, 命令:%+v, 命令值:%v]", mapping.NodeId, mapping.Cmd, value)
				// 若控制失败重试，最多3次
				for i := 0; i < 3; i++ {
					_, ok = template.ControlProcess(data)
					if ok {
						break
					}
					time.Sleep(100 * time.Millisecond)
				}
				break outer
			}
		}
	}
	return nil
}
