package main

import (
	"pidAgent/mbserver"
	"time"

	"github.com/gogf/gf/os/gcfg"
	log "github.com/gogf/gf/os/glog"
)

//运行时，公共变量
var PARA = parameters{
	Kp:            gcfg.Instance().GetInt("pid.Kp"),
	Ki:            gcfg.Instance().GetInt("pid.Ki"),
	Kd:            gcfg.Instance().GetInt("pid.Kd"),
	Ts:            gcfg.Instance().GetInt("pid.Ts"),
	Sv:            gcfg.Instance().GetInt("pid.Sv"),
	TempPrecision: gcfg.Instance().GetInt("pid.tempPrecision"),
}

type parameters struct {
	Kp            int
	Ki            int
	Kd            int
	Ts            int
	Sv            int
	TempPrecision int
}

//开启modbus tcp server
//PLC、触摸屏交互
func StartMbserver() {

	//读配置文件，获取侦听IP及端口
	serverUrl := gcfg.Instance().GetString("mbserver.serverURL")
	if serverUrl == "" {
		serverUrl = "127.0.0.1:8502"
	}

	serv := mbserver.NewServer()

	//初始化寄存器值
	setParaToRegister(serv)

	//注册自定义处理函数
	serv.RegisterFunctionHandler(6, writeHoldingRegister)

	//侦听端口
	err := serv.ListenTCP(serverUrl)
	if err != nil {
		log.Errorf("%v\n", err)
	}
	defer serv.Close()

	// Wait forever
	for {
		time.Sleep(1 * time.Second)
	}
}

// 自定义
// 写单个寄存器指令
// WriteHoldingRegister function 6, write a holding register to internal memory.
func writeHoldingRegister(s *mbserver.Server, frame mbserver.Framer) ([]byte, *mbserver.Exception) {
	register, value := mbserver.RegisterAddressAndValue(frame)
	log.Debug("register:", register, "new value:", value)

	setRegisterToPara(register, value)

	s.HoldingRegisters[register] = value
	return frame.GetData()[0:4], &mbserver.Success
}

//同步公共变量到保持寄存器
func setParaToRegister(s *mbserver.Server) {
	s.HoldingRegisters[10] = uint16(PARA.Kp)
	s.HoldingRegisters[11] = uint16(PARA.Ki)
	s.HoldingRegisters[12] = uint16(PARA.Kd)
	s.HoldingRegisters[13] = uint16(PARA.Ts)
	s.HoldingRegisters[14] = uint16(PARA.Sv)
}

//同步保持寄存器数值到公共变量，并更新配置文件
func setRegisterToPara(register int, value uint16) {
	switch register {
	case 10:
		//到公共变量
		PARA.Kp = int(value)
		//更新配置文件
		err := gcfg.Instance().Set("pid.Kp", int(value))
		if err != nil {
			log.Error("save Kp", err)
		}
	case 11:
		PARA.Ki = int(value)
		err := gcfg.Instance().Set("pid.Ki", int(value))
		if err != nil {
			log.Error("save Ki", err)
		}
	case 12:
		PARA.Kd = int(value)
		err := gcfg.Instance().Set("pid.Kd", int(value))
		if err != nil {
			log.Error("save Kd", err)
		}
	case 13:
		PARA.Ts = int(value)
		err := gcfg.Instance().Set("pid.Ts", int(value))
		if err != nil {
			log.Error("save Ts", err)
		}
	case 14:
		PARA.Sv = int(value)
		err := gcfg.Instance().Set("pid.Sv", int(value))
		if err != nil {
			log.Error("save Sv", err)
		}
	default:
		//忽略，未使用的寄存器
		log.Warning("ignore", register, value)
	}
}
