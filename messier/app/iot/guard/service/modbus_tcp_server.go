package service

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/tbrandon/mbserver"
)

// ModbusTcpServer ModbusTCP服务器
type ModbusTcpServer struct {
	Id        int
	Port      int
	Server    *mbserver.Server
	Running   bool
	Mutex     sync.RWMutex
	Clients   map[string]*ModbusTcpClient
	Registers *ModbusRegisters
}

// ModbusTcpClient ModbusTCP客户端连接
type ModbusTcpClient struct {
	Conn     net.Conn
	Addr     string
	LastTime time.Time
}

// ModbusRegisters Modbus寄存器管理
type ModbusRegisters struct {
	Mutex sync.RWMutex
	// 保持寄存器 (40001-49999)
	HoldingRegisters map[uint16]uint16
	// 输入寄存器 (30001-39999)
	InputRegisters map[uint16]uint16
	// 线圈状态 (00001-09999)
	Coils map[uint16]bool
	// 离散输入 (10001-19999)
	DiscreteInputs map[uint16]bool
}

var (
	modbusTcpServers = make(map[int]*ModbusTcpServer)
	serverMutex      sync.RWMutex
	portToServiceId  = make(map[int]int) // 端口到服务ID的映射
)

// StartModbusTcpServer 启动ModbusTCP服务器
func StartModbusTcpServer(port int, serviceId int) error {
	serverMutex.Lock()
	defer serverMutex.Unlock()

	// 检查服务器是否已存在
	if _, exists := modbusTcpServers[port]; exists {
		return fmt.Errorf("ModbusTCP服务器已在端口 %d 运行", port)
	}

	// 创建寄存器管理器
	registers := &ModbusRegisters{
		HoldingRegisters: make(map[uint16]uint16),
		InputRegisters:   make(map[uint16]uint16),
		Coils:            make(map[uint16]bool),
		DiscreteInputs:   make(map[uint16]bool),
	}

	// 创建mbserver实例
	server := mbserver.NewServer()

	// 设置寄存器处理器
	server.RegisterFunctionHandler(1, registers.handleReadCoils)
	server.RegisterFunctionHandler(2, registers.handleReadDiscreteInputs)
	server.RegisterFunctionHandler(3, registers.handleReadHoldingRegisters)
	server.RegisterFunctionHandler(4, registers.handleReadInputRegisters)
	server.RegisterFunctionHandler(5, registers.handleWriteSingleCoil)
	server.RegisterFunctionHandler(6, registers.handleWriteSingleRegister)
	server.RegisterFunctionHandler(15, registers.handleWriteMultipleCoils)
	server.RegisterFunctionHandler(16, registers.handleWriteMultipleRegisters)

	// 启动服务器
	err := server.ListenTCP(fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("启动ModbusTCP服务器失败 [端口:%d]: %v", port, err)
	}

	// 创建服务器实例
	modbusServer := &ModbusTcpServer{
		Id:        serviceId,
		Port:      port,
		Server:    server,
		Running:   true,
		Clients:   make(map[string]*ModbusTcpClient),
		Registers: registers,
	}

	modbusTcpServers[port] = modbusServer

	glog.Infof("ModbusTCP服务器启动成功 [端口:%d]", port)

	// 启动监控协程
	go modbusServer.monitor()

	return nil
}

// StopModbusTcpServer 停止ModbusTCP服务器
func StopModbusTcpServer(port int) error {
	serverMutex.Lock()
	defer serverMutex.Unlock()

	server, exists := modbusTcpServers[port]
	if !exists {
		return fmt.Errorf("ModbusTCP服务器未在端口 %d 运行", port)
	}

	// 停止服务器
	server.Running = false
	if server.Server != nil {
		server.Server.Close()
	}

	// 关闭所有客户端连接
	server.Mutex.Lock()
	for _, client := range server.Clients {
		client.Conn.Close()
	}
	server.Clients = make(map[string]*ModbusTcpClient)
	server.Mutex.Unlock()

	// 从服务器映射中删除
	delete(modbusTcpServers, port)

	glog.Infof("ModbusTCP服务器已停止 [端口:%d]", port)

	return nil
}

// monitor 监控服务器状态
func (s *ModbusTcpServer) monitor() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for s.Running {
		select {
		case <-ticker.C:
			s.Mutex.RLock()
			clientCount := len(s.Clients)
			s.Mutex.RUnlock()

			if clientCount > 0 {
				glog.Debugf("ModbusTCP服务器状态 [端口:%d, 客户端数:%d]", s.Port, clientCount)
			}
		}
	}
}

// handleReadCoils 处理读线圈状态 (功能码 01)
func (r *ModbusRegisters) handleReadCoils(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	// 检查frame是否为nil
	if frame == nil {
		return nil, &mbserver.IllegalDataValue
	}

	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	// 解析请求数据
	data := frame.GetData()
	// 检查data是否为nil
	if data == nil {
		return nil, &mbserver.IllegalDataValue
	}
	if len(data) < 4 {
		return nil, &mbserver.IllegalDataValue
	}

	startAddr := binary.BigEndian.Uint16(data[0:2])
	quantity := binary.BigEndian.Uint16(data[2:4])

	// 检查数量范围
	if quantity < 1 || quantity > 2000 {
		return nil, &mbserver.IllegalDataValue
	}

	// 检查地址范围
	endAddr := startAddr + quantity - 1
	if endAddr == 65535 {
		return nil, &mbserver.IllegalDataAddress
	}

	// 构造响应数据
	byteCount := (quantity + 7) / 8
	response := make([]byte, 1+byteCount)
	response[0] = byte(byteCount)

	// 读取线圈状态并打包
	for i := uint16(0); i < quantity; i++ {
		addr := startAddr + i
		if value, exists := r.Coils[addr]; exists && value {
			byteIndex := i / 8
			bitIndex := i % 8
			response[1+byteIndex] |= (1 << bitIndex)
		}
	}

	glog.Debugf("读线圈 [起始地址:%d, 数量:%d]", startAddr, quantity)
	return response, &mbserver.Success
}

// handleReadDiscreteInputs 处理读离散输入 (功能码 02)
func (r *ModbusRegisters) handleReadDiscreteInputs(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	// 解析请求数据
	data := frame.GetData()
	if len(data) < 4 {
		return nil, &mbserver.IllegalDataValue
	}

	startAddr := binary.BigEndian.Uint16(data[0:2])
	quantity := binary.BigEndian.Uint16(data[2:4])

	// 检查数量范围
	if quantity < 1 || quantity > 2000 {
		return nil, &mbserver.IllegalDataValue
	}

	// 检查地址范围
	endAddr := startAddr + quantity - 1
	if endAddr == 65535 {
		return nil, &mbserver.IllegalDataAddress
	}

	// 构造响应数据
	byteCount := (quantity + 7) / 8
	response := make([]byte, 1+byteCount)
	response[0] = byte(byteCount)

	// 读取离散输入状态并打包
	for i := uint16(0); i < quantity; i++ {
		addr := startAddr + i
		if value, exists := r.DiscreteInputs[addr]; exists && value {
			byteIndex := i / 8
			bitIndex := i % 8
			response[1+byteIndex] |= (1 << bitIndex)
		}
	}

	glog.Debugf("读离散输入 [起始地址:%d, 数量:%d]", startAddr, quantity)
	return response, &mbserver.Success
}

// handleReadHoldingRegisters 处理读保持寄存器 (功能码 03)
func (r *ModbusRegisters) handleReadHoldingRegisters(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	// 解析请求数据
	data := frame.GetData()
	if len(data) < 4 {
		return nil, &mbserver.IllegalDataValue
	}

	startAddr := binary.BigEndian.Uint16(data[0:2])
	quantity := binary.BigEndian.Uint16(data[2:4])

	// 检查数量范围
	if quantity < 1 || quantity > 125 {
		return nil, &mbserver.IllegalDataValue
	}

	// 检查地址范围
	endAddr := startAddr + quantity - 1
	if endAddr == 65535 {
		return nil, &mbserver.IllegalDataAddress
	}

	// 构造响应数据
	byteCount := quantity * 2
	response := make([]byte, 1+byteCount)
	response[0] = byte(byteCount)

	// 读取保持寄存器值
	for i := uint16(0); i < quantity; i++ {
		addr := startAddr + i
		value := r.HoldingRegisters[addr]
		binary.BigEndian.PutUint16(response[1+i*2:], value)
	}

	glog.Debugf("读保持寄存器 [起始地址:%d, 数量:%d]", startAddr, quantity)
	return response, &mbserver.Success
}

// handleReadInputRegisters 处理读输入寄存器 (功能码 04)
func (r *ModbusRegisters) handleReadInputRegisters(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	// 解析请求数据
	data := frame.GetData()
	if len(data) < 4 {
		return nil, &mbserver.IllegalDataValue
	}

	startAddr := binary.BigEndian.Uint16(data[0:2])
	quantity := binary.BigEndian.Uint16(data[2:4])

	// 检查数量范围
	if quantity < 1 || quantity > 125 {
		return nil, &mbserver.IllegalDataValue
	}

	// 检查地址范围
	endAddr := startAddr + quantity - 1
	if endAddr == 65535 {
		return nil, &mbserver.IllegalDataAddress
	}

	// 构造响应数据
	byteCount := quantity * 2
	response := make([]byte, 1+byteCount)
	response[0] = byte(byteCount)

	// 读取输入寄存器值
	for i := uint16(0); i < quantity; i++ {
		addr := startAddr + i
		value := r.InputRegisters[addr]
		binary.BigEndian.PutUint16(response[1+i*2:], value)
	}

	glog.Debugf("读输入寄存器 [起始地址:%d, 数量:%d]", startAddr, quantity)
	return response, &mbserver.Success
}

// handleWriteSingleCoil 处理写单个线圈 (功能码 05)
func (r *ModbusRegisters) handleWriteSingleCoil(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	// 解析请求数据
	data := frame.GetData()
	if len(data) < 4 {
		return nil, &mbserver.IllegalDataValue
	}

	addr := binary.BigEndian.Uint16(data[0:2])
	value := binary.BigEndian.Uint16(data[2:4])

	// 检查地址范围
	if addr >= 65535 {
		return nil, &mbserver.IllegalDataAddress
	}

	// 检查值是否有效 (0x0000 或 0xFF00)
	var coilValue bool
	switch value {
	case 0x0000:
		coilValue = false
	case 0xFF00:
		coilValue = true
	default:
		return nil, &mbserver.IllegalDataValue
	}

	// 设置线圈值
	r.Coils[addr] = coilValue

	// 使用辅助函数设置响应数据
	mbserver.SetDataWithRegisterAndNumber(frame, addr, 1)

	glog.Debugf("写单个线圈 [地址:%d, 值:%v]", addr, coilValue)
	return frame.GetData(), &mbserver.Success
}

// handleWriteSingleRegister 处理写单个寄存器 (功能码 06)
func (r *ModbusRegisters) handleWriteSingleRegister(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	// 解析请求数据
	data := frame.GetData()
	if len(data) < 4 {
		return nil, &mbserver.IllegalDataValue
	}

	addr := binary.BigEndian.Uint16(data[0:2])
	value := binary.BigEndian.Uint16(data[2:4])

	// 检查地址范围
	if addr == 65535 {
		return nil, &mbserver.IllegalDataAddress
	}

	// 设置寄存器值
	r.HoldingRegisters[addr] = value

	// 异步处理控制指令，避免阻塞Modbus响应
	go func() {
		// 获取当前端口对应的服务ID
		serverMutex.RLock()
		var serviceId int
		for _, server := range modbusTcpServers {
			if server.Registers == r {
				serviceId = server.Id
				break
			}
		}
		serverMutex.RUnlock()
		if serviceId > 0 {
			// 触发控制事件，由数据同步服务处理
			triggerControlEvent(serviceId, addr, value)
		}
	}()
	// 使用辅助函数设置响应数据
	mbserver.SetDataWithRegisterAndNumber(frame, addr, 1)

	return frame.GetData(), &mbserver.Success
}

// handleWriteMultipleCoils 处理写多个线圈 (功能码 15)
func (r *ModbusRegisters) handleWriteMultipleCoils(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	// 解析请求数据
	data := frame.GetData()
	if len(data) < 5 {
		return nil, &mbserver.IllegalDataValue
	}

	startAddr := binary.BigEndian.Uint16(data[0:2])
	quantity := binary.BigEndian.Uint16(data[2:4])
	byteCount := data[4]

	// 检查数量范围
	if quantity < 1 || quantity > 1968 {
		return nil, &mbserver.IllegalDataValue
	}

	// 验证字节数
	expectedByteCount := byte((quantity + 7) / 8)
	if byteCount != expectedByteCount || len(data) < 5+int(byteCount) {
		return nil, &mbserver.IllegalDataValue
	}

	// 检查地址范围
	endAddr := startAddr + quantity - 1
	if endAddr == 65535 {
		return nil, &mbserver.IllegalDataAddress
	}

	// 写入线圈值
	for i := uint16(0); i < quantity; i++ {
		addr := startAddr + i
		byteIndex := i / 8
		bitIndex := i % 8
		value := (data[5+byteIndex] & (1 << bitIndex)) != 0
		r.Coils[addr] = value
	}

	// 使用辅助函数设置响应数据
	mbserver.SetDataWithRegisterAndNumber(frame, startAddr, quantity)

	glog.Debugf("写多个线圈 [起始地址:%d, 数量:%d]", startAddr, quantity)
	return frame.GetData(), &mbserver.Success
}

// handleWriteMultipleRegisters 处理写多个寄存器 (功能码 16)
func (r *ModbusRegisters) handleWriteMultipleRegisters(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	// 解析请求数据
	data := frame.GetData()
	if len(data) < 5 {
		return nil, &mbserver.IllegalDataValue
	}

	startAddr := binary.BigEndian.Uint16(data[0:2])
	quantity := binary.BigEndian.Uint16(data[2:4])
	byteCount := data[4]

	// 检查数量范围
	if quantity < 1 || quantity > 123 {
		return nil, &mbserver.IllegalDataValue
	}

	// 验证字节数
	expectedByteCount := byte(quantity * 2)
	if byteCount != expectedByteCount || len(data) < 5+int(byteCount) {
		return nil, &mbserver.IllegalDataValue
	}

	// 检查地址范围
	endAddr := startAddr + quantity - 1
	if endAddr == 65535 {
		return nil, &mbserver.IllegalDataAddress
	}

	// 提取要写入的寄存器值
	values := make([]uint16, quantity)
	for i := uint16(0); i < quantity; i++ {
		values[i] = binary.BigEndian.Uint16(data[5+i*2:])
	}

	// 写入寄存器值
	for i := uint16(0); i < quantity; i++ {
		addr := startAddr + i
		r.HoldingRegisters[addr] = values[i]
	}

	// 使用辅助函数设置响应数据
	mbserver.SetDataWithRegisterAndNumber(frame, startAddr, quantity)

	glog.Debugf("写多个寄存器 [起始地址:%d, 数量:%d]", startAddr, quantity)
	return frame.GetData(), nil
}

// SetHoldingRegister 设置保持寄存器值
func (r *ModbusRegisters) SetHoldingRegister(addr uint16, value uint16) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()
	r.HoldingRegisters[addr] = value
	glog.Debugf("设置保持寄存器 [地址:%d, 值:%d]", addr, value)
}

// GetHoldingRegister 获取保持寄存器值
func (r *ModbusRegisters) GetHoldingRegister(addr uint16) uint16 {
	r.Mutex.RLock()
	defer r.Mutex.RUnlock()
	if value, exists := r.HoldingRegisters[addr]; exists {
		return value
	}
	return 0
}

// SetInputRegister 设置输入寄存器值
func (r *ModbusRegisters) SetInputRegister(addr uint16, value uint16) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()
	r.InputRegisters[addr] = value
	glog.Debugf("设置输入寄存器 [地址:%d, 值:%d]", addr, value)
}

// GetInputRegister 获取输入寄存器值
func (r *ModbusRegisters) GetInputRegister(addr uint16) uint16 {
	r.Mutex.RLock()
	defer r.Mutex.RUnlock()
	if value, exists := r.InputRegisters[addr]; exists {
		return value
	}
	return 0
}

// SetCoil 设置线圈状态
func (r *ModbusRegisters) SetCoil(addr uint16, value bool) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()
	r.Coils[addr] = value
	glog.Debugf("设置线圈 [地址:%d, 值:%v]", addr, value)
}

// GetCoil 获取线圈状态
func (r *ModbusRegisters) GetCoil(addr uint16) bool {
	r.Mutex.RLock()
	defer r.Mutex.RUnlock()
	if value, exists := r.Coils[addr]; exists {
		return value
	}
	return false
}

// SetDiscreteInput 设置离散输入状态
func (r *ModbusRegisters) SetDiscreteInput(addr uint16, value bool) {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()
	r.DiscreteInputs[addr] = value
	glog.Debugf("设置离散输入 [地址:%d, 值:%v]", addr, value)
}

// GetDiscreteInput 获取离散输入状态
func (r *ModbusRegisters) GetDiscreteInput(addr uint16) bool {
	r.Mutex.RLock()
	defer r.Mutex.RUnlock()
	if value, exists := r.DiscreteInputs[addr]; exists {
		return value
	}
	return false
}

// GetModbusTcpServerStatus 获取ModbusTCP服务器状态
func GetModbusTcpServerStatus(port int) (bool, int) {
	serverMutex.RLock()
	defer serverMutex.RUnlock()

	server, exists := modbusTcpServers[port]
	if !exists {
		return false, 0
	}

	server.Mutex.RLock()
	clientCount := len(server.Clients)
	server.Mutex.RUnlock()

	return server.Running, clientCount
}

// GetAllModbusTcpServerStatus 获取所有ModbusTCP服务器状态
func GetAllModbusTcpServerStatus() map[int]g.Map {
	serverMutex.RLock()
	defer serverMutex.RUnlock()

	status := make(map[int]g.Map)
	for port, server := range modbusTcpServers {
		server.Mutex.RLock()
		clientCount := len(server.Clients)
		server.Mutex.RUnlock()

		status[port] = g.Map{
			"running":     server.Running,
			"clientCount": clientCount,
		}
	}
	return status
}

// GetModbusRegisters 获取指定端口的Modbus寄存器管理器
func GetModbusRegisters(port int) *ModbusRegisters {
	serverMutex.RLock()
	defer serverMutex.RUnlock()

	server, exists := modbusTcpServers[port]
	if !exists {
		return nil
	}

	return server.Registers
}

// SetPortToServiceIdMapping 设置端口到服务ID的映射
func SetPortToServiceIdMapping(port, serviceId int) {
	serverMutex.Lock()
	defer serverMutex.Unlock()
	portToServiceId[port] = serviceId
}

// triggerControlEvent 触发控制事件
func triggerControlEvent(serviceId int, addr uint16, value uint16) {
	// 获取数据同步服务实例并处理控制指令
	dataSyncService := GetDataSyncService()
	if dataSyncService != nil {
		err := dataSyncService.processControlCommand(serviceId, addr, value)
		if err != nil {
			glog.Errorf("处理控制指令失败 [服务ID:%d, 地址:%d, 值:%d]: %v", serviceId, addr, value, err)
		}
	} else {
		glog.Warningf("数据同步服务未初始化，无法处理控制指令 [服务ID:%d, 地址:%d, 值:%d]", serviceId, addr, value)
	}
}
