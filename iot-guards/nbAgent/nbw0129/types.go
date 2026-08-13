package nbw0129

import (
	"encoding/binary"
	//log "github.com/gogf/gf/os/glog"
)

type Msg struct {
	Act  string // 操作
	Data string // 数据
}

type Nbw0129Frame struct {
	preBytes  []byte //
	startByte uint8  // 帧起始符
	MeterType uint8  // 表计类型代码
	Address   []byte // 表计地址
	Function  uint8  // 控制码
	Length    uint8  // 数据域长度
	DataFlag  uint16 // 数据标识
	BandCode  uint8  // 代码
	Data      []byte // 数据
	CS        uint8  // 校验码
	endByte   uint8  // 结束位
}

func (frame *Nbw0129Frame) Bytes() []byte {
	var bytes []byte
	bytes = append(bytes, byte(frame.startByte))
	bytes = append(bytes, byte(frame.MeterType))
	bytes = append(bytes, frame.Address...)
	bytes = append(bytes, byte(frame.Function))
	bytes = append(bytes, byte(frame.Length))
	//	bytes = append(bytes, frame.DataFlag...)
	buf := make([]byte, 2)
	binary.LittleEndian.PutUint16(buf, frame.DataFlag)
	bytes = append(bytes, buf...)
	bytes = append(bytes, byte(frame.BandCode))
	bytes = append(bytes, frame.Data...)
	//crc
	frame.CS = crc(bytes)
	bytes = append(bytes, byte(frame.CS))
	bytes = append(bytes, byte(frame.endByte))
	return append(frame.preBytes, bytes...)
}
func (frame *Nbw0129Frame) SetAddress(channel string) error {
	addr, err := decodeAddressStringToBytes(string(channel[0:14]))
	if err != nil {
		return err
	}
	band, err := hexStringToUint8(string(channel[14:]))
	if err != nil {
		return err
	}
	frame.preBytes = []byte{0xFE, 0xFE, 0xFE}
	frame.startByte = 0x68
	frame.MeterType = 0x10
	frame.Address = addr
	frame.BandCode = band
	frame.endByte = 0x16
	return nil
}

func (frame *Nbw0129Frame) SetFuncAndDataFlag(cmd uint8, dataFlag uint16) {
	frame.Function = cmd
	frame.DataFlag = dataFlag
}

func (frame *Nbw0129Frame) DoJYW(data []byte) []byte {
	buf := make([]byte, 2)
	//转换数据标识为字节数组
	binary.LittleEndian.PutUint16(buf, frame.DataFlag)
	buf = append(buf, frame.BandCode)
	buf = append(buf, data...)
	//log.Debug("jyw buf: %x", buf)
	return doJYW(buf)
}

func (frame *Nbw0129Frame) SetData(data []byte) {
	frame.Data = data
	frame.Length = uint8(len(data) + 3)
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
