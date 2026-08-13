package nbe0923

import (
	"errors"
	//	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gogf/gf/net/gtcp"
	log "github.com/gogf/gf/os/glog"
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

func RecvNbe0923FrameWithTimeout(conn *gtcp.Conn, timeOut time.Duration, f bool) (addr []byte, frame *Nbe0923Frame, err error) {
	packet, err := conn.RecvWithTimeout(0, timeOut)
	if err != nil {
		return nil, nil, err
	} else {
		log.Debugf("recv : %x", packet)
		//上报：心跳包
		//Check if the packet is heartbeat
		if packet[0] != 0x68 {
			//心跳包
			channel, mt := decodeHeatbeatPacket(packet)
			if mt == -1 {
				conn.Close()
				return nil, nil, errors.New("wrong frame bytes")
			}
			//回传0x78  0x68
			//发送表计
			err = SendNbe0923FrameWithTimeout(conn, []byte{0x78, 0x68}, SENDTIMEOUT)
			if err != nil {
				log.Errorf("heartbeat send back error:%s", err)
				conn.Close()
				//返回，结束协程
			}
			log.Info(conn.RemoteAddr(), channel, "heartbeat ok")
			return nil, nil, errors.New("heartbeat")
		} else {

			//TODO
			//上报：金额报警

			//TODO
			//上报：拉合闸状态回传

			//正常响应
			if len(packet) < 12 {

				return nil, nil, errors.New("too short response")
			}
			if packet[len(packet)-1] != 0x16 {

				return nil, nil, errors.New("wrong frame bytes")
			}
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
			frame := &Nbe0923Frame{
				startByte: uint8(packet[0]),
				Address:   []byte{packet[1], packet[2], packet[3], packet[4], packet[5], packet[6]},
				sepByte:   uint8(packet[7]),
				Function:  uint8(packet[8]),
				Length:    uint8(packet[9]),

				CS:      uint8(packet[len(packet)-2]),
				endByte: uint8(packet[len(packet)-1]),
			}
			if frame.Length > 0 && frame.Length < 4 {
				//小于4
				//均作为数据处理
				frame.Data = packet[10:(10 + frame.Length)]

				//TODO
				//等于4的情况
			} else if frame.Length > 4 {
				//大于4
				//均按包含DataFlag处理
				frame.DataFlag = []byte{packet[10], packet[11], packet[12], packet[13]}
				frame.Data = packet[14:(len(packet) - 2)]
			}
			// Check expected vs actual packet length.

			if int(frame.Length) != len(frame.DataFlag)+len(frame.Data) {
				log.Debug("frame:%+v", frame)
				return nil, nil, fmt.Errorf("specified packet length does not match actual packet length")
			}

			return frame.Address, frame, nil
		}
	}
}

func RecvNbe0923FrameWithTimeout2(conn *gtcp.Conn, timeOut time.Duration, f bool) (recv []byte, frame *Nbe0923Frame, err error) {
	packet, err := conn.RecvWithTimeout(0, timeOut)
	if err != nil {
		return nil, nil, err
	} else {
		recv = packet
		//log.Debugf("recv : %x", recv)
		//上报：心跳包
		//Check if the packet is heartbeat
		if packet[0] != 0x68 {
			//心跳包
			channel, mt := decodeHeatbeatPacket(packet)
			if mt == -1 {
				conn.Close()
				return nil, nil, errors.New("wrong frame bytes")
			}
			//回传0x78  0x68
			//发送表计
			err = SendNbe0923FrameWithTimeout(conn, []byte{0x78, 0x68}, SENDTIMEOUT)
			if err != nil {
				log.Errorf("heartbeat send back error:%s", err)
				conn.Close()
				//返回，结束协程
			}
			log.Info(conn.RemoteAddr(), channel, "heartbeat ok")
			return nil, nil, errors.New("heartbeat")
		} else {

			//TODO
			//上报：金额报警

			//TODO
			//上报：拉合闸状态回传

			//正常响应
			if len(packet) < 12 {

				return nil, nil, errors.New("too short response")
			}
			if packet[len(packet)-1] != 0x16 {

				return nil, nil, errors.New("wrong frame bytes")
			}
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
			frame := &Nbe0923Frame{
				startByte: uint8(packet[0]),
				Address:   []byte{packet[1], packet[2], packet[3], packet[4], packet[5], packet[6]},
				sepByte:   uint8(packet[7]),
				Function:  uint8(packet[8]),
				Length:    uint8(packet[9]),

				CS:      uint8(packet[len(packet)-2]),
				endByte: uint8(packet[len(packet)-1]),
			}
			if frame.Length > 0 && frame.Length < 4 {
				//小于4
				//均作为数据处理
				frame.Data = packet[10:(10 + frame.Length)]

				//TODO
				//等于4的情况
			} else if frame.Length > 4 {
				//大于4
				//均按包含DataFlag处理
				frame.DataFlag = []byte{packet[10], packet[11], packet[12], packet[13]}
				frame.Data = packet[14:(len(packet) - 2)]
			}
			// Check expected vs actual packet length.

			if int(frame.Length) != len(frame.DataFlag)+len(frame.Data) {
				log.Debugf("frame:%+v", frame)
				return nil, nil, fmt.Errorf("specified packet length does not match actual packet length")
			}

			return frame.Address, frame, nil
		}
	}
}

func SendNbe0923FrameWithTimeout(conn *gtcp.Conn, data []byte, timeOut time.Duration) (err error) {
	err = conn.SendWithTimeout(data, timeOut)
	if err != nil {
		conn.Close()
		//返回，结束协程
	}
	return
}

func WaitAndProcessHearbeat(conn *gtcp.Conn, timeOut time.Duration) (isSucessed bool, channel string, mt int, err error) {

	dataBytes, err := conn.RecvWithTimeout(0, timeOut)

	if err != nil {
		isSucessed = false
		if IsTimeout(err) {
			// 超时
			// 未收到表计上报信息

			log.Warning(conn.RemoteAddr(), "check timeout", timeOut)
			err = nil
		} else {
			//其他错误，主动关闭连接
			log.Warning(conn.RemoteAddr(), err)
		}
		return
	}
	log.Debugf("recv : %x", dataBytes)
	channel, mt = decodeHeatbeatPacket(dataBytes)
	//心跳包
	if mt > 0 {
		isSucessed = true
		// 成功收到上报信息
		log.Info(conn.RemoteAddr(), channel, "checkin")
		//回传0x78  0x68
		//发送表计
		time.Sleep(50 * time.Millisecond)
		err = SendNbe0923FrameWithTimeout(conn, []byte{0x78, 0x68}, SENDTIMEOUT)
		if err != nil {
			log.Errorf("heartbeat send back error:%s", err)

			//返回，结束协程
			isSucessed = false
			return
		}
		return
	}
	isSucessed = false
	return
}

func WaitAndProcessHearbeat2(conn *gtcp.Conn, timeOut time.Duration) (isSucessed bool, channel string, mt int, data map[string]interface{}, err error) {
	data = make(map[string]interface{})
	dataBytes, err := conn.RecvWithTimeout(0, timeOut)

	if err != nil {
		isSucessed = false
		if IsTimeout(err) {
			// 超时
			// 未收到表计上报信息

			log.Warning(conn.RemoteAddr(), "check timeout", timeOut)
			err = nil
		} else {
			//其他错误，主动关闭连接
			log.Warning(conn.RemoteAddr(), err)
		}
		return
	}
	log.Debugf("recv : %x", dataBytes)
	channel, mt, data = decodeHeatbeatPacket2(dataBytes)
	//心跳包
	if mt > 0 {
		isSucessed = true
		// 成功收到上报信息
		log.Info(conn.RemoteAddr(), channel, "checkin")
		//回传0x78  0x68
		//发送表计
		time.Sleep(50 * time.Millisecond)
		err = SendNbe0923FrameWithTimeout(conn, []byte{0x78, 0x68}, SENDTIMEOUT)
		if err != nil {
			log.Errorf("heartbeat send back error:%s", err)

			//返回，结束协程
			isSucessed = false
			return
		}
		return
	}
	isSucessed = false
	return
}
