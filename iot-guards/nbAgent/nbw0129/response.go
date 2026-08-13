package nbw0129

import (
	"encoding/binary"
	"fmt"

	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/net/gtcp"
)

// 81H/1F90H
// 读表计数据
func onMeterData(conn *gtcp.Conn, frame *Nbw0129Frame) map[string]interface{} {
	Data = make(map[string]interface{})

	// Data["band_code"] = uint8(frame.Data[0])

	if frame.Data[4] == 0x2C {
		Data["cumulative"] = float64(binary.LittleEndian.Uint32(frame.Data[0:4])) / float64(10)
	} else {
		Data["cumulative"] = (float64(binary.LittleEndian.Uint32(frame.Data[0:4])) / float64(10)) * float64(-1)
	}

	if frame.Data[9] == 0x2C {
		Data["surplus"] = float64(binary.LittleEndian.Uint32(frame.Data[4:9])) / float64(10)
	} else {
		Data["surplus"] = (float64(binary.LittleEndian.Uint32(frame.Data[4:9])) / float64(10)) * float64(-1)
	}

	Data["update_at"] = encodeMeterDatetimeToGolangTime(frame.Data[10:17])
	Data["status_fa"], Data["status_ba"], Data["status_me"], Data["status_op"] = decodeStatusS0(frame.Data[17])
	Data["error_code"] = fmt.Sprintf("%x", frame.Data[18])
	// Data["data_field_src"] = frame.Data[20:22]

	return Data
	// log.Debug("81H/1F90H from [%s]: %x", conn.RemoteAddr().String(), frame)
}

// 84H/13A0H
// 多次卡充值
func onMeterCharge(conn *gtcp.Conn, frame *Nbw0129Frame) map[string]interface{} {
	Charge = make(map[string]interface{})

	// Charge["band_code"] = uint8(frame.Data[0])
	Charge["status_fa"], Charge["status_ba"], Charge["status_me"], Charge["status_op"] = decodeStatusS0(frame.Data[0])
	Charge["error_code"] = fmt.Sprintf("%x", frame.Data[1])
	Charge["reserve"] = uint8(frame.Data[2])
	// Charge["data_field_src"] = frame.Data[4:6]

	return Charge
	// log.Debug("84H/13A0H from [%s]: %x", conn.RemoteAddr().String(), frame)
}

// 84H/55AAH
func onMeterReport(conn *gtcp.Conn, frame *Nbw0129Frame) map[string]interface{} {
	Report = make(map[string]interface{})

	// Report["band_code"] = uint8(frame.Data[0])
	Report["card_type"] = uint8(frame.Data[0])
	Report["recharge_times"] = binary.LittleEndian.Uint16(frame.Data[1:3])
	if frame.Data[7] == 0x2C {
		Report["purchase"] = float64(binary.LittleEndian.Uint32(frame.Data[3:7])) / float64(10)
	} else {
		Report["purchase"] = (float64(binary.LittleEndian.Uint32(frame.Data[3:7])) / float64(10)) * float64(-1)
	}

	if frame.Data[12] == 0x2C {
		Report["cumulative"] = float64(binary.LittleEndian.Uint32(frame.Data[8:12])) / float64(10)
	} else {
		Report["cumulative"] = (float64(binary.LittleEndian.Uint32(frame.Data[8:12])) / float64(10)) * float64(-1)
	}

	if frame.Data[17] == 0x2C {
		Report["surplus"] = float64(binary.LittleEndian.Uint32(frame.Data[13:17])) / float64(10)
	} else {
		Report["surplus"] = (float64(binary.LittleEndian.Uint32(frame.Data[13:17])) / float64(10)) * float64(-1)
	}

	Report["stock"] = float64(binary.LittleEndian.Uint32(append(frame.Data[18:21], 0x00))) / float64(10)
	Report["alarm"] = uint8(frame.Data[21])
	Report["signal_quality"] = uint8(frame.Data[22])
	Report["error_rate"] = uint8(frame.Data[23])
	Report["update_at"] = encodeMeterDatetimeToGolangTime(frame.Data[24:30])
	Report["status_fa"], Report["status_ba"], Report["status_me"], Report["status_op"] = decodeStatusS0(frame.Data[30])
	Report["error_code"] = fmt.Sprintf("%x", frame.Data[31])
	Report["random"] = uint8(frame.Data[32])
	Report["area_code"] = binary.LittleEndian.Uint16(frame.Data[33:35])
	// Report["data_field_src"] = frame.Data[36:38]

	return Report
	// log.Debug("84H/55AAH from [%s]: %x", conn.RemoteAddr().String(), frame)

}

// 84H/20A0H
// 设置囤积量和报警量响应
func onMeterAlarmMounts(conn *gtcp.Conn, frame *Nbw0129Frame) map[string]interface{} {
	AlarmMounts = make(map[string]interface{})

	// AlarmMounts["band_code"] = uint8(frame.Data[0])
	AlarmMounts["status_fa"], AlarmMounts["status_ba"], AlarmMounts["status_me"], AlarmMounts["status_op"] = decodeStatusS0(frame.Data[0])
	AlarmMounts["error_code"] = fmt.Sprintf("%x", frame.Data[1])
	AlarmMounts["reserve"] = uint8(frame.Data[2])
	// AlarmMounts["data_field_src"] = frame.Data[4:6]

	return AlarmMounts
	// log.Debug("84H/20A0H from [%s]: %x", conn.RemoteAddr().String(), frame)

}

// AAH/17A0H
func onMeterValve(conn *gtcp.Conn, frame *Nbw0129Frame) map[string]interface{} {
	Valve = make(map[string]interface{})

	// Valve["band_code"] = uint8(frame.Data[0])
	Valve["status_fa"], Valve["status_ba"], Valve["status_me"], Valve["status_op"] = decodeStatusS0(frame.Data[0])
	Valve["error_code"] = fmt.Sprintf("%x", frame.Data[1])
	Valve["reserve"] = uint8(frame.Data[2])
	// Valve["data_field_src"] = frame.Data[4:6]

	return Valve
	// log.Debug("84H/20A0H from [%s]: %x", conn.RemoteAddr().String(), frame)

}
func onClientHello(conn *gtcp.Conn, msg *Msg) {
	log.Debug("hello message from [%s]: %s", conn.RemoteAddr().String(), msg.Data)
	SendPkg(conn, msg.Act, "Nice to meet you!")
}

func onClientHeartBeat(conn *gtcp.Conn, msg *Msg) {
	log.Debug("heartbeat from [%s]", conn.RemoteAddr().String())
}
