package nbe0923

import (
	"fmt"

	log "github.com/gogf/gf/os/glog"
)

type Msg struct {
	Act  string // 操作
	Data string // 数据
}

type Nbe0923Frame struct {
	startByte uint8  // 帧起始符
	Address   []byte // 表计地址
	sepByte   uint8  // 帧起始符
	Function  uint8  // 控制码
	Length    uint8  // 数据域长度
	DataFlag  []byte // 数据标识
	Data      []byte // 数据
	CS        uint8  // 校验码
	endByte   uint8  // 结束位
}

func (frame *Nbe0923Frame) Bytes() []byte {
	var bytes []byte
	bytes = append(bytes, byte(frame.startByte))
	bytes = append(bytes, frame.Address...)
	bytes = append(bytes, byte(frame.sepByte))
	bytes = append(bytes, byte(frame.Function))
	bytes = append(bytes, byte(frame.Length))
	bytes = append(bytes, frame.DataFlag...)
	bytes = append(bytes, frame.Data...)
	//crc
	frame.CS = crc(bytes)
	bytes = append(bytes, byte(frame.CS))
	bytes = append(bytes, byte(frame.endByte))
	//log.Debug("frame bytes: %x", bytes)
	return bytes
}
func (frame *Nbe0923Frame) SetAddress(channel string) error {
	addr, err := decodeAddressStringToBytes(channel)
	if err != nil {
		return err
	}

	frame.startByte = 0x68
	frame.sepByte = 0x68
	frame.Address = addr
	frame.endByte = 0x16
	return nil
}

func (frame *Nbe0923Frame) SetFuncAndDataFlag(cmd uint8, dataFlag []byte) {
	frame.Function = cmd
	frame.Length = uint8(len(dataFlag))
	frame.DataFlag = dataFlag
}

func (frame *Nbe0923Frame) SetData(data []byte) {
	frame.Data = data
	frame.Length = uint8(len(data)) + uint8(len(frame.DataFlag))
}

func decodeHeatbeatPacket(dataBytes []byte) (channel string, mt int) {
	channel, _ = decodeAddressBytesToString(dataBytes[:6])
	if len(dataBytes) == 23 {
		log.Info("single-phrase meter")
		singleUu := rBCDToValue(dataBytes[6:6+2]) / 10
		singleIi := rBCDToValue(dataBytes[8:8+3]) / 100
		singlePkw := rBCDToValue(dataBytes[11:11+3]) / 10000
		singlePf := rBCDToValue(dataBytes[14:14+2]) / 1000
		singleKwh := rBCDToValue(dataBytes[16:16+4]) / 100
		singleBa := rBCDToValue(dataBytes[20:]) / 100
		log.Infof("address: %s,U:%.1f I:%.3f P:%.4f Pf:%.3f Kwh:%.2f Ba:%.2f",
			channel,
			singleUu,
			singleIi,
			singlePkw,
			singlePf,
			singleKwh,
			singleBa)
		mt = 1
		return
	}
	if len(dataBytes) == 52 {
		log.Info("three-phrase meter")
		Ua := rBCDToValue(dataBytes[6:6+2]) / 10
		Ub := rBCDToValue(dataBytes[8:8+2]) / 10
		Uc := rBCDToValue(dataBytes[10:10+2]) / 10
		Ia := rBCDToValue(dataBytes[12:12+3]) / 1000
		Ib := rBCDToValue(dataBytes[15:15+3]) / 1000
		Ic := rBCDToValue(dataBytes[18:18+3]) / 1000
		Pa := rBCDToValue(dataBytes[21:21+3]) / 10000
		Pb := rBCDToValue(dataBytes[24:24+3]) / 10000
		Pc := rBCDToValue(dataBytes[27:27+3]) / 10000
		Qa := rBCDToValue(dataBytes[30:30+3]) / 10000
		Qb := rBCDToValue(dataBytes[33:33+3]) / 10000
		Qc := rBCDToValue(dataBytes[36:36+3]) / 10000
		Pf := rBCDToValue(dataBytes[39:39+2]) / 1000
		Kwh := rBCDToValue(dataBytes[41:41+4]) / 100
		Kvarh := rBCDToValue(dataBytes[45:45+4]) / 100
		Ba := rBCDToValue(dataBytes[49:]) / 100
		log.Infof("address: %s,U:%.1f/%.1f/%.1f I:%.3f/%.3f/%.3f P:%.4f/%.4f/%.4f Q:%.4f/%.4f/%.4f Pf:%.3f Kwh:%.2f Kvarh:%.2f Ba:%.2f",
			channel,
			Ua, Ub, Uc,
			Ia, Ib, Ic,
			Pa, Pb, Pc,
			Qa, Qb, Qc,
			Pf,
			Kwh, Kvarh,
			Ba)
		mt = 3
		return
	}
	mt = -1
	return
}

func decodeHeatbeatPacket2(dataBytes []byte) (channel string, mt int, data map[string]interface{}) {
	data = make(map[string]interface{})

	data["recv"] = fmt.Sprintf("%x", dataBytes)
	channel, _ = decodeAddressBytesToString(dataBytes[:6])
	if len(dataBytes) == 23 {
		log.Info("single-phrase meter")
		singleUu := rBCDToValue(dataBytes[6:6+2]) / 10
		singleIi := rBCDToValue(dataBytes[8:8+3]) / 100
		singlePkw := rBCDToValue(dataBytes[11:11+3]) / 10000
		singlePf := rBCDToValue(dataBytes[14:14+2]) / 1000
		singleKwh := rBCDToValue(dataBytes[16:16+4]) / 100
		singleBa := rBCDToValue(dataBytes[20:]) / 100
		log.Infof("address: %s,U:%.1f I:%.3f P:%.4f Pf:%.3f Kwh:%.2f Ba:%.2f",
			channel,
			singleUu,
			singleIi,
			singlePkw,
			singlePf,
			singleKwh,
			singleBa)
		data["u"] = singleUu
		data["i"] = singleIi
		data["p"] = singlePkw
		data["pf"] = singlePf
		data["ep"] = singleKwh
		data["ba"] = singleBa
		mt = 1
		return
	}
	if len(dataBytes) == 52 {
		log.Info("three-phrase meter")
		Ua := rBCDToValue(dataBytes[6:6+2]) / 10
		Ub := rBCDToValue(dataBytes[8:8+2]) / 10
		Uc := rBCDToValue(dataBytes[10:10+2]) / 10
		Ia := rBCDToValue(dataBytes[12:12+3]) / 1000
		Ib := rBCDToValue(dataBytes[15:15+3]) / 1000
		Ic := rBCDToValue(dataBytes[18:18+3]) / 1000
		Pa := rBCDToValue(dataBytes[21:21+3]) / 10000
		Pb := rBCDToValue(dataBytes[24:24+3]) / 10000
		Pc := rBCDToValue(dataBytes[27:27+3]) / 10000
		Qa := rBCDToValue(dataBytes[30:30+3]) / 10000
		Qb := rBCDToValue(dataBytes[33:33+3]) / 10000
		Qc := rBCDToValue(dataBytes[36:36+3]) / 10000
		Pf := rBCDToValue(dataBytes[39:39+2]) / 1000
		Kwh := rBCDToValue(dataBytes[41:41+4]) / 100
		Kvarh := rBCDToValue(dataBytes[45:45+4]) / 100
		Ba := rBCDToValue(dataBytes[49:]) / 100
		log.Infof("address: %s,U:%.1f/%.1f/%.1f I:%.3f/%.3f/%.3f P:%.4f/%.4f/%.4f Q:%.4f/%.4f/%.4f Pf:%.3f Kwh:%.2f Kvarh:%.2f Ba:%.2f",
			channel,
			Ua, Ub, Uc,
			Ia, Ib, Ic,
			Pa, Pb, Pc,
			Qa, Qb, Qc,
			Pf,
			Kwh, Kvarh,
			Ba)

		data["ua"] = Ua
		data["ub"] = Ub
		data["uc"] = Uc
		data["ia"] = Ia
		data["ib"] = Ib
		data["ic"] = Ic
		data["pa"] = Pa
		data["pb"] = Pb
		data["pc"] = Pc
		data["qa"] = Qa
		data["qb"] = Qb
		data["qc"] = Qc
		data["pf"] = Pf
		data["ep"] = Kwh
		data["eq"] = Kvarh
		data["ba"] = Ba
		mt = 3
		return
	}
	mt = -1
	return
}

// 用户充值指令返回数据
var Report map[string]interface{}

// 读表计指令返回数据
var Data map[string]interface{}

// 多次卡充值指令返回数据
var Charge map[string]interface{}

// 设置屯计量报警量指令返回数据
var AlarmMounts map[string]interface{}

// 卸阀门控制指令返回数据
var Valve map[string]interface{}
