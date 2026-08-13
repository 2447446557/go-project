package nbw0129

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/net/gtcp"
)

// 自定义格式发送消息包
func SendPkg(conn *gtcp.Conn, act string, data ...string) error {
	s := ""
	if len(data) > 0 {
		s = data[0]
	}
	msg, err := json.Marshal(Msg{
		Act:  act,
		Data: s,
	})
	if err != nil {
		panic(err)
	}
	return conn.SendPkg(msg)
}

// 自定义格式接收消息包
func RecvPkg(conn *gtcp.Conn) (msg *Msg, err error) {
	if data, err := conn.RecvPkg(); err != nil {
		return nil, err
	} else {
		msg = &Msg{}
		err = json.Unmarshal(data, msg)
		if err != nil {
			return nil, fmt.Errorf("invalid package structure: %s", err.Error())
		}
		return msg, err
	}
}

func RecvNbw0129FrameWithTimeout(conn *gtcp.Conn, timeOut time.Duration) (frame *Nbw0129Frame, err error) {

	if packet, err := conn.RecvWithTimeout(0, timeOut); err != nil {
		return nil, err
	} else {

		// Check if the packet is too short.
		if len(packet) < 24 {
			return nil, fmt.Errorf("TCP Frame error: packet less than 24 bytes")
		}
		log.Debug("recv : %x", packet)
		startBytePosition := 0
		for k, v := range packet {
			if v == 0xFE {
				continue
			} else {
				startBytePosition = k
				break
			}
		}

		packet = packet[startBytePosition:]

		if uint8(packet[10]) < 3 {
			return nil, fmt.Errorf("specified packet length less than 3")
		}
		frame := &Nbw0129Frame{
			startByte: uint8(packet[0]),
			MeterType: uint8(packet[1]),
			Address:   []byte{packet[2], packet[3], packet[4], packet[5], packet[6], packet[7], packet[8]},
			Function:  uint8(packet[9]),
			Length:    uint8(packet[10]),
		}
		// Check expected vs actual packet length.
		if int(frame.Length) != len(frame.Data)+3 {
			return nil, fmt.Errorf("specified packet length does not match actual packet length")
		}
		//长度符合后
		frame.DataFlag = binary.LittleEndian.Uint16(packet[11:13])
		frame.BandCode = uint8(packet[13])
		frame.Data = packet[14:(11 + uint8(packet[10]))]
		frame.CS = uint8(packet[11+uint8(packet[10])])
		frame.endByte = uint8(packet[11+uint8(packet[10])+1])

		jyw := doJYW(packet[11:(len(packet) - 4)])
		// log.Debug("jyw: %x", jyw)
		if (jyw[0] == packet[len(packet)-3]) && (jyw[1] == packet[len(packet)-4]) {
			return nil, fmt.Errorf("jyw check error")
		}
		return frame, nil
	}
}
