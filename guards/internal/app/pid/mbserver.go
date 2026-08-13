package pid

import (
	"time"

	"github.com/baiqingenergy/guards/internal/app/pid/mbserver"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
)

// StartMbserver 启动 ModbusTCP server，PLC/触摸屏通过 Holding 寄存器 10-14 调节参数。
func StartMbserver(cfg *Config) error {
	serv := mbserver.NewServer()

	// 初始化寄存器值
	setParaToRegister(serv)

	// 注册自定义写寄存器处理
	serv.RegisterFunctionHandler(6, writeHoldingRegister)

	// 侦听端口
	if err := serv.ListenTCP(cfg.Mbserver.ServerURL); err != nil {
		logx.S.Errorf("%v", err)
		return err
	}
	defer serv.Close()
	logx.S.Infof("modbus tcp server listen %s", cfg.Mbserver.ServerURL)

	// 保持服务运行
	for {
		time.Sleep(1 * time.Second)
	}
}

// writeHoldingRegister 写单个保持寄存器（功能码 6）。
func writeHoldingRegister(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	register, value := mbserver.RegisterAddressAndValue(frame)
	logx.S.Debugf("register: %v, new value: %v", register, value)

	setRegisterToPara(register, value)

	s.HoldingRegisters[register] = value
	return frame.GetData()[0:4], &mbserver.Success
}

// setParaToRegister 同步公共参数到保持寄存器。
func setParaToRegister(s *mbserver.Server) {
	s.HoldingRegisters[10] = uint16(PARA.Kp)
	s.HoldingRegisters[11] = uint16(PARA.Ki)
	s.HoldingRegisters[12] = uint16(PARA.Kd)
	s.HoldingRegisters[13] = uint16(PARA.Ts)
	s.HoldingRegisters[14] = uint16(PARA.Sv)
}

// setRegisterToPara 同步保持寄存器数值到公共参数。
func setRegisterToPara(register int, value uint16) {
	switch register {
	case 10:
		PARA.Kp = int(value)
	case 11:
		PARA.Ki = int(value)
	case 12:
		PARA.Kd = int(value)
	case 13:
		PARA.Ts = int(value)
	case 14:
		PARA.Sv = int(value)
	default:
		logx.S.Warnf("ignore register %v value %v", register, value)
	}
}
