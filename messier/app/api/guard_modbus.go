package api

import (
	"messier/app/iot/guard/service"
	"strconv"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
)

type guardModbus struct {
	SystemBase
}

var GuardModbus = new(guardModbus)

// GetModbusRegisters
// @Summary 获取Modbus寄存器数据
// @Description 获取指定端口的Modbus寄存器数据
// @X-module  {"name":"guard"}
// @Tags modbus,20241101NEW
// @Accept json
// @Produce json
// @Param port query int true "端口号"
// @Param type query string true "寄存器类型" Enums(holding,input,coil,discrete)
// @Param start query int true "起始地址"
// @Param count query int true "数量"
// @Success 200 {object} response.Response{data=object} "成功返回"
// @Router /api/v1/guard/modbus/registers [GET]
func (s *guardModbus) GetModbusRegisters(r *ghttp.Request) {
	port := r.GetInt("port")
	regType := r.GetString("type")
	start := r.GetInt("start")
	count := r.GetInt("count")

	if count <= 0 || count > 100 {
		count = 10 // 默认读取10个
	}

	registers := service.GetModbusRegisters(port)
	if registers == nil {
		s.FailJsonExit(r, "Modbus服务器未运行或端口不存在")
		return
	}

	var data g.Map
	switch regType {
	case "holding":
		values := make([]g.Map, 0)
		for i := 0; i < count; i++ {
			addr := uint16(start + i)
			value := registers.GetHoldingRegister(addr)
			values = append(values, g.Map{
				"address": addr,
				"value":   value,
			})
		}
		data = g.Map{"type": "holding", "values": values}

	case "input":
		values := make([]g.Map, 0)
		for i := 0; i < count; i++ {
			addr := uint16(start + i)
			value := registers.GetInputRegister(addr)
			values = append(values, g.Map{
				"address": addr,
				"value":   value,
			})
		}
		data = g.Map{"type": "input", "values": values}

	case "coil":
		values := make([]g.Map, 0)
		for i := 0; i < count; i++ {
			addr := uint16(start + i)
			value := registers.GetCoil(addr)
			values = append(values, g.Map{
				"address": addr,
				"value":   value,
			})
		}
		data = g.Map{"type": "coil", "values": values}

	case "discrete":
		values := make([]g.Map, 0)
		for i := 0; i < count; i++ {
			addr := uint16(start + i)
			value := registers.GetDiscreteInput(addr)
			values = append(values, g.Map{
				"address": addr,
				"value":   value,
			})
		}
		data = g.Map{"type": "discrete", "values": values}

	default:
		s.FailJsonExit(r, "不支持的寄存器类型")
		return
	}

	s.SusJsonExit(r, data)
}

// SetModbusRegister
// @Summary 设置Modbus寄存器值
// @Description 设置指定端口的Modbus寄存器值
// @X-module  {"name":"guard"}
// @Tags modbus,20241101NEW
// @Accept json
// @Produce json
// @Param port query int true "端口号"
// @Param type query string true "寄存器类型" Enums(holding,input,coil,discrete)
// @Param address query int true "寄存器地址"
// @Param value query string true "寄存器值"
// @Success 200 {object} response.Response{} "成功返回"
// @Router /api/v1/guard/modbus/register [PUT]
func (s *guardModbus) SetModbusRegister(r *ghttp.Request) {
	port := r.GetInt("port")
	regType := r.GetString("type")
	address := r.GetInt("address")
	valueStr := r.GetString("value")

	registers := service.GetModbusRegisters(port)
	if registers == nil {
		s.FailJsonExit(r, "Modbus服务器未运行或端口不存在")
		return
	}

	addr := uint16(address)

	switch regType {
	case "holding":
		value, err := strconv.ParseUint(valueStr, 10, 16)
		if err != nil {
			s.FailJsonExit(r, "无效的寄存器值")
			return
		}
		registers.SetHoldingRegister(addr, uint16(value))

	case "input":
		value, err := strconv.ParseUint(valueStr, 10, 16)
		if err != nil {
			s.FailJsonExit(r, "无效的寄存器值")
			return
		}
		registers.SetInputRegister(addr, uint16(value))

	case "coil":
		value, err := strconv.ParseBool(valueStr)
		if err != nil {
			s.FailJsonExit(r, "无效的线圈值")
			return
		}
		registers.SetCoil(addr, value)

	case "discrete":
		value, err := strconv.ParseBool(valueStr)
		if err != nil {
			s.FailJsonExit(r, "无效的离散输入值")
			return
		}
		registers.SetDiscreteInput(addr, value)

	default:
		s.FailJsonExit(r, "不支持的寄存器类型")
		return
	}

	s.SusJsonExit(r, "设置寄存器值成功")
}

// GetModbusServerStatus
// @Summary 获取Modbus服务器状态
// @Description 获取指定端口的Modbus服务器状态
// @X-module  {"name":"guard"}
// @Tags modbus,20241101NEW
// @Accept json
// @Produce json
// @Param port query int true "端口号"
// @Success 200 {object} response.Response{data=object} "成功返回"
// @Router /api/v1/guard/modbus/status [GET]
func (s *guardModbus) GetModbusServerStatus(r *ghttp.Request) {
	port := r.GetInt("port")
	running, clientCount := service.GetModbusTcpServerStatus(port)
	data := g.Map{
		"port":        port,
		"running":     running,
		"clientCount": clientCount,
	}

	s.SusJsonExit(r, data)
}

// GetAllModbusServerStatus
// @Summary 获取所有Modbus服务器状态
// @Description 获取所有Modbus服务器的状态
// @X-module  {"name":"guard"}
// @Tags modbus,20241101NEW
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=object} "成功返回"
// @Router /api/v1/guard/modbus/status/all [GET]
func (s *guardModbus) GetAllModbusServerStatus(r *ghttp.Request) {
	status := service.GetAllModbusTcpServerStatus()
	s.SusJsonExit(r, status)
}
