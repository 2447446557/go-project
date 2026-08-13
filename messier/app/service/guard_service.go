package service

import (
	"context"
	"messier/app/dao"
	modbusService "messier/app/iot/guard/service"
	"messier/app/model"
	"messier/app/model/request"
	"time"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
)

type guardService struct{}

var GuardService = new(guardService)

// SelectListByPage 分页查询服务列表
func (s *guardService) SelectListByPage(req *model.GuardServiceSearchReq) (total, page int, list []*model.GuardService, err error) {
	m := dao.GuardService.C().Ctx(context.TODO())
	if req != nil {
		if req.Name != "" {
			m = m.Where("name like ?", "%"+req.Name+"%")
		}
		if req.Type != "" {
			m = m.Where("type = ?", req.Type)
		}
		if req.Status != 0 {
			m = m.Where("status = ?", req.Status)
		}
		if req.BeginTime != "" {
			m = m.Where("create_time >= ? ", req.BeginTime)
		}
		if req.EndTime != "" {
			m = m.Where("create_time <= ?", req.EndTime)
		}
	}
	total, err = m.Count()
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
	err = m.Page(page, req.PageSize).Order("create_time desc").Scan(&list)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取数据失败")
		return
	}
	return
}

// AddService 添加服务
func (s *guardService) AddService(req *model.GuardServiceAddReq) error {
	// 验证服务类型
	allowedTypes := []string{"modbusTcp"}
	isValidType := false
	for _, t := range allowedTypes {
		if t == req.Type {
			isValidType = true
			break
		}
	}
	if !isValidType {
		return gerror.New("不支持的服务类型，当前仅支持：modbusTcp")
	}

	// 检查服务名称是否已存在
	exist, err := dao.GuardService.CheckNameExist(req.Name)
	if err != nil {
		return gerror.New("检查服务名称失败")
	}
	if exist {
		return gerror.New("服务名称已存在")
	}

	// 检查端口是否被占用
	portExist, err := dao.GuardService.CheckPortExist(req.Port)
	if err != nil {
		return gerror.New("检查端口失败")
	}
	if portExist {
		return gerror.New("端口已被占用")
	}

	// 创建服务
	serviceData := &model.GuardService{
		Name:        req.Name,
		Type:        req.Type,
		Port:        req.Port,
		Status:      2, // 默认停用状态
		Description: req.Description,
		CreateTime:  time.Now(),
		UpdateTime:  time.Now(),
	}

	_, err = dao.GuardService.CreateAndGetId(serviceData)
	if err != nil {
		return gerror.New("创建服务失败")
	}

	return nil
}

// ModifyService 修改服务
func (s *guardService) ModifyService(req *model.GuardServiceModifyReq) error {
	// 验证服务类型
	allowedTypes := []string{"modbusTcp"}
	isValidType := false
	for _, t := range allowedTypes {
		if t == req.Type {
			isValidType = true
			break
		}
	}
	if !isValidType {
		return gerror.New("不支持的服务类型，当前仅支持：modbusTcp")
	}

	// 检查服务是否存在
	existService, err := dao.GuardService.GetById(req.Id)
	if err != nil {
		return gerror.New("服务不存在")
	}

	// 检查服务名称是否已存在（排除当前服务）
	nameExist, err := dao.GuardService.CheckNameExist(req.Name, req.Id)
	if err != nil {
		return gerror.New("检查服务名称失败")
	}
	if nameExist {
		return gerror.New("服务名称已存在")
	}

	// 检查端口是否被占用（排除当前服务）
	portExist, err := dao.GuardService.CheckPortExist(req.Port, req.Id)
	if err != nil {
		return gerror.New("检查端口失败")
	}
	if portExist {
		return gerror.New("端口已被占用")
	}

	// 如果服务正在运行且端口发生变化，需要先停止服务
	if existService.Status == 1 && existService.Port != req.Port {
		// 停止当前服务
		modbusService.StopModbusTcpServer(existService.Port)
	}

	// 更新服务信息
	serviceData := &model.GuardService{
		Id:          req.Id,
		Name:        req.Name,
		Type:        req.Type,
		Port:        req.Port,
		Description: req.Description,
		UpdateTime:  time.Now(),
	}

	err = dao.GuardService.Update(serviceData)
	if err != nil {
		return gerror.New("更新服务失败")
	}

	// 如果服务是启用状态，重新启动服务
	if existService.Status == 1 {
		modbusService.StartModbusTcpServer(req.Port, req.Id)
	}

	// 重启数据同步服务以重新加载配置
	dataSyncService := modbusService.GetDataSyncService()
	if dataSyncService != nil {
		err = dataSyncService.ReloadServices()
		if err != nil {
			glog.Errorf("重新加载数据同步服务配置失败: %v", err)
		}
	}

	return nil
}

// DeleteService 删除服务
func (s *guardService) DeleteService(req *model.GuardServiceDeleteReq) error {
	// 检查服务是否存在
	existService, err := dao.GuardService.GetById(req.Id)
	if err != nil {
		return gerror.New("服务不存在")
	}

	// 如果服务正在运行，先停止服务
	if existService.Status == 1 {
		modbusService.StopModbusTcpServer(existService.Port)
	}

	// 删除服务
	err = dao.GuardService.Delete(req.Id)
	if err != nil {
		return gerror.New("删除服务失败")
	}

	// 重启数据同步服务以重新加载配置
	dataSyncService := modbusService.GetDataSyncService()
	if dataSyncService != nil {
		err = dataSyncService.ReloadServices()
		if err != nil {
			glog.Errorf("重新加载数据同步服务配置失败: %v", err)
		}
	}

	return nil
}

// SetServiceStatus 设置服务状态
func (s *guardService) SetServiceStatus(req *model.GuardServiceStatusReq) error {
	// 检查服务是否存在
	_, err := dao.GuardService.GetById(req.Id)
	if err != nil {
		return gerror.New("服务不存在")
	}

	// 更新服务状态
	err = dao.GuardService.UpdateStatus(req.Id, req.Status)
	if err != nil {
		return gerror.New("更新服务状态失败")
	}

	// 根据状态启动或停止服务
	if req.Status == 1 {
		// 启动服务
		existService, err := dao.GuardService.GetById(req.Id)
		if err != nil {
			return gerror.New("服务不存在")
		}
		if existService.Type == "modbusTcp" {
			modbusService.StartModbusTcpServer(existService.Port, req.Id)
		}
	} else {
		// 停止服务
		existService, err := dao.GuardService.GetById(req.Id)
		if err != nil {
			return gerror.New("服务不存在")
		}
		if existService.Type == "modbusTcp" {
			modbusService.StopModbusTcpServer(existService.Port)
		}
	}

	// 重启数据同步服务以重新加载配置
	dataSyncService := modbusService.GetDataSyncService()
	if dataSyncService != nil {
		err = dataSyncService.ReloadServices()
		if err != nil {
			glog.Errorf("重新加载数据同步服务配置失败: %v", err)
		}
	}

	return nil
}

// GetServiceById 根据ID获取服务
func (s *guardService) GetServiceById(id int) (*model.GuardService, error) {
	service, err := dao.GuardService.GetById(id)
	if err != nil {
		return nil, gerror.New("获取服务信息失败")
	}
	return service, nil
}

// GetAllServices 获取所有服务
func (s *guardService) GetAllServices() ([]*model.GuardService, error) {
	services, err := dao.GuardService.GetAll()
	if err != nil {
		return nil, gerror.New("获取服务列表失败")
	}
	return services, nil
}

// GetServicesByStatus 根据状态获取服务列表
func (s *guardService) GetServicesByStatus(status int) ([]*model.GuardService, error) {
	services, err := dao.GuardService.GetByStatus(status)
	if err != nil {
		return nil, gerror.New("获取服务列表失败")
	}
	return services, nil
}

// InitServices 初始化所有启用的服务
func (s *guardService) InitServices() error {
	services, err := dao.GuardService.GetByStatus(1)
	if err != nil {
		glog.Errorf("获取启用服务列表失败: %v", err)
		return err
	}

	for _, service := range services {
		if service.Type == "modbusTcp" {
			err := modbusService.StartModbusTcpServer(service.Port, service.Id)
			if err != nil {
				glog.Errorf("启动ModbusTCP服务失败 [端口:%d]: %v", service.Port, err)
			} else {
				glog.Infof("启动ModbusTCP服务成功 [端口:%d]", service.Port)
			}
		}
	}

	return nil
}
