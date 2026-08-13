package commInterface

import (
	"messier/app/dao"
	"messier/app/util/common"
	"time"

	"github.com/goburrow/modbus"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

// ModbusTcpInterfaceParam ModbusTCP接口参数
type ModbusTcpInterfaceParam struct {
	IP       string `json:"ip"`       // IP地址
	Port     string `json:"port"`     // 端口号
	Timeout  int    `json:"timeout"`  // 通信超时(ms)
	Interval int    `json:"interval"` // 通信间隔(ms)
}

// CommunicationModbusTcpTemplate ModbusTCP通信模板
type CommunicationModbusTcpTemplate struct {
	CommunicationBase
	Param   ModbusTcpInterfaceParam  `json:"param"` // 接口参数
	Handler *modbus.TCPClientHandler `json:"-"`     // TCP通信句柄
	Client  modbus.Client            `json:"-"`     // Modbus客户端
}

var CommunicationModbusTcpMap = make([]*CommunicationModbusTcpTemplate, 0)

func (c *CommunicationModbusTcpTemplate) Open() bool {
	if c.Status != 1 {
		return false
	}

	handler := modbus.NewTCPClientHandler(c.Param.IP + ":" + c.Param.Port)
	handler.Timeout = time.Duration(c.Param.Timeout) * time.Millisecond
	handler.SlaveId = 1

	err := handler.Connect()
	if err != nil {
		glog.Errorf("ModbusTCP [%s:%s] 连接失败: %v", c.Param.IP, c.Param.Port, err)
		return false
	}

	c.Handler = handler
	c.Client = modbus.NewClient(handler)
	glog.Debugf("ModbusTCP [%s:%s] 连接成功", c.Param.IP, c.Param.Port)
	c.RunStatus = CommunicateOn
	return true
}

func (c *CommunicationModbusTcpTemplate) Close() bool {
	if c.Handler != nil {
		err := c.Handler.Close()
		if err != nil {
			glog.Errorf("ModbusTCP [%s:%s] 关闭失败: %v", c.Param.IP, c.Param.Port, err)
			return false
		}
		glog.Debugf("ModbusTCP [%s:%s] 关闭成功", c.Param.IP, c.Param.Port)
	}
	return true
}

// 添加 CRC 计算函数
func calculateCRC(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b)
		for i := 0; i < 8; i++ {
			if crc&0x0001 != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

func (c *CommunicationModbusTcpTemplate) WriteData(data []byte) ([]byte, error) {
	if len(data) < 3 {
		return emptyByte, nil
	}

	if c.Handler != nil && c.Client != nil {
		// 解析ModbusRTU报文
		slaveId := data[0]  // 从站地址
		funcCode := data[1] // 功能码

		c.Handler.SlaveId = uint8(slaveId)

		switch funcCode {
		case 0x03: // 读保持寄存器
			if len(data) < 6 {
				return emptyByte, nil
			}
			startAddr := uint16(data[2])<<8 | uint16(data[3]) // 起始地址
			quantity := uint16(data[4])<<8 | uint16(data[5])  // 读取数量

			response, err := c.Client.ReadHoldingRegisters(startAddr, quantity)
			if err != nil {
				glog.Errorf("ModbusTCP [%s:%s] 读保持寄存器失败: %v", c.Param.IP, c.Param.Port, err)
				c.Reset()
				return emptyByte, err
			}

			// 构造返回报文: 从站地址+功能码+字节数+数据
			result := make([]byte, 0)
			result = append(result, slaveId, funcCode, byte(len(response)))
			result = append(result, response...)

			// 计算并添加CRC校验
			crc := calculateCRC(result)
			result = append(result, byte(crc&0xFF), byte(crc>>8))

			return result, nil

		case 0x04: // 读输入寄存器
			if len(data) < 6 {
				return emptyByte, nil
			}
			startAddr := uint16(data[2])<<8 | uint16(data[3]) // 起始地址
			quantity := uint16(data[4])<<8 | uint16(data[5])  // 读取数量

			response, err := c.Client.ReadInputRegisters(startAddr, quantity)
			if err != nil {
				glog.Errorf("ModbusTCP [%s:%s] 读输入寄存器失败: %v", c.Param.IP, c.Param.Port, err)
				c.Reset()
				return emptyByte, err
			}

			// 构造返回报文: 从站地址+功能码+字节数+数据
			result := make([]byte, 0)
			result = append(result, slaveId, funcCode, byte(len(response)))
			result = append(result, response...)

			// 计算并添加CRC校验
			crc := calculateCRC(result)
			result = append(result, byte(crc&0xFF), byte(crc>>8))

			return result, nil

		case 0x06: // 写单个寄存器
			if len(data) < 6 {
				return emptyByte, nil
			}
			regAddr := uint16(data[2])<<8 | uint16(data[3])  // 寄存器地址
			regValue := uint16(data[4])<<8 | uint16(data[5]) // 寄存器值

			_, err := c.Client.WriteSingleRegister(regAddr, regValue)
			if err != nil {
				glog.Errorf("ModbusTCP [%s:%s] 写单个寄存器失败: %v", c.Param.IP, c.Param.Port, err)
				c.Reset()
				return emptyByte, err
			}
			return data, nil

		case 0x10: // 写多个寄存器
			if len(data) < 7 {
				return emptyByte, nil
			}
			regAddr := uint16(data[2])<<8 | uint16(data[3])  // 起始地址
			regCount := uint16(data[4])<<8 | uint16(data[5]) // 寄存器数量
			byteCount := data[6]                             // 字节数

			if len(data) < 7+int(byteCount) {
				return emptyByte, nil
			}

			values := make([]byte, byteCount)
			copy(values, data[7:7+byteCount])

			_, err := c.Client.WriteMultipleRegisters(regAddr, regCount, values)
			if err != nil {
				glog.Errorf("ModbusTCP [%s:%s] 写多个寄存器失败: %v", c.Param.IP, c.Param.Port, err)
				c.Reset()
				return emptyByte, err
			}

			return data, nil
		case 0x02: // 读离散输入寄存器
			if len(data) < 7 {
				return emptyByte, nil
			}
			startAddr := uint16(data[2])<<8 | uint16(data[3]) // 起始地址
			quantity := uint16(data[4])<<8 | uint16(data[5])  // 读取数量
			response, err := c.Client.ReadDiscreteInputs(startAddr, quantity)
			if err != nil {
				glog.Errorf("ModbusTCP [%s:%s] 读离散输入寄存器失败: %v", c.Param.IP, c.Param.Port, err)
				c.Reset()
				return emptyByte, err
			}
			// 构造返回报文: 从站地址+功能码+字节数+数据
			result := make([]byte, 0)
			result = append(result, slaveId, funcCode, byte(len(response)))
			result = append(result, response...)

			// 计算并添加CRC校验
			crc := calculateCRC(result)
			result = append(result, byte(crc&0xFF), byte(crc>>8))

			return result, nil
		case 0x01: // 读线圈状态
			if len(data) < 7 {
				return emptyByte, nil
			}
			startAddr := uint16(data[2])<<8 | uint16(data[3]) // 起始地址
			quantity := uint16(data[4])<<8 | uint16(data[5])  // 读取数量
			response, err := c.Client.ReadCoils(startAddr, quantity)
			if err != nil {
				glog.Errorf("ModbusTCP [%s:%s] 读线圈状态失败: %v", c.Param.IP, c.Param.Port, err)
				c.Reset()
				return emptyByte, err
			}
			// 构造返回报文: 从站地址+功能码+字节数+数据
			result := make([]byte, 0)
			result = append(result, slaveId, funcCode, byte(len(response)))
			result = append(result, response...)

			// 计算并添加CRC校验
			crc := calculateCRC(result)
			result = append(result, byte(crc&0xFF), byte(crc>>8))

			return result, nil
		case 0x05: // 写多个线圈
			if len(data) < 7 {
				return emptyByte, nil
			}
			startAddr := uint16(data[2])<<8 | uint16(data[3]) // 起始地址
			quantity := uint16(data[4])<<8 | uint16(data[5])  // 写入数量
			byteCount := data[6]                              // 字节数

			if len(data) < 7+int(byteCount) {
				return emptyByte, nil
			}

			values := make([]byte, byteCount)
			copy(values, data[7:7+byteCount])

			_, err := c.Client.WriteMultipleCoils(startAddr, quantity, values)
			if err != nil {
				glog.Errorf("ModbusTCP [%s:%s] 写多个线圈失败: %v", c.Param.IP, c.Param.Port, err)
				c.Reset()
				return emptyByte, err
			}

			return data, nil
		default:
			glog.Errorf("ModbusTCP [%s:%s] 不支持的功能码: %v", c.Param.IP, c.Param.Port, funcCode)
			return emptyByte, nil
		}
	} else {
		c.Reset()
	}
	return emptyByte, nil
}

func (c *CommunicationModbusTcpTemplate) ReadData(data []byte) int {
	return 0
}

func (c *CommunicationModbusTcpTemplate) GetName() string {
	return c.Name
}

func (c *CommunicationModbusTcpTemplate) GetParamName() string {
	return c.Param.IP + ":" + c.Param.Port
}

func (c *CommunicationModbusTcpTemplate) GetTimeOut() int {
	return c.Param.Timeout
}

func (c *CommunicationModbusTcpTemplate) GetInterval() int {
	return c.Param.Interval
}

func (c *CommunicationModbusTcpTemplate) GetType() int {
	return CommTypeTcpClient
}

func (c *CommunicationModbusTcpTemplate) GetTypeName() string {
	return "ModbusTcp"
}

func (c *CommunicationModbusTcpTemplate) GetId() uint {
	return c.Id
}

func (c *CommunicationModbusTcpTemplate) UpdateName(name string) {
	c.Name = name
}

func (c *CommunicationModbusTcpTemplate) Reset() {
	if c.RunStatus == CommunicateRetry {
		return
	}
	// 禁用状态不重连
	if c.Status == 2 {
		return
	}
	c.RunStatus = CommunicateRetry
	go func() {
		for {
			if c.Open() {
				c.RunStatus = CommunicateOn
				return
			}
			time.Sleep(5 * time.Second)
		}
	}()
}

func ReadCommModbusTcpInterfaceListFromDB() bool {
	commModbusTcpInterfaceData, err := dao.GuardCommunication.GetsByType(common.GuardModbusTcp)
	if err != nil {
		glog.Errorf("通信接口[ModbusTCP]读取失败: %v", err)
		return false
	}

	for _, d := range commModbusTcpInterfaceData {
		t := CommunicationModbusTcpTemplate{
			CommunicationBase: CommunicationBase{
				Name:      d.Name,
				Type:      d.Type,
				Id:        uint(d.Id),
				Status:    d.Status,
				RunStatus: CommunicateOff,
			},
		}
		param := ModbusTcpInterfaceParam{}
		err = gconv.Scan(d.Param, &param)
		if err != nil {
			glog.Errorf("通信接口[ModbusTCP]参数格式化失败: %v", err)
			return false
		}
		t.Param = param
		CommunicationModbusTcpMap = append(CommunicationModbusTcpMap, &t)
	}
	glog.Debug("通信接口[ModbusTCP]初始化成功")
	return true
}
