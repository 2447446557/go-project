package nbw0129

import (
	//"crem/keeping"
	"fmt"
	"time"

	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/net/gtcp"
)

func ProcessRead(conn *gtcp.Conn, timeOut time.Duration) (isSucessed bool, channel string) {

	frame, err := RecvNbw0129FrameWithTimeout(conn, timeOut)
	if err != nil {
		isSucessed = false
		if IsTimeout(err) {
			//读取超时
			log.Warning(err)
		} else {
			//其他错误
			log.Error(err)
		}
		return
	}
	address, _ := decodeAddressBytesToString(frame.Address)
	channel = address + fmt.Sprintf("%x", frame.BandCode)
	switch frame.Function {
	case 0x81:
		//0x1F90
		//读表计数据响应
		//datamap := onMeterData(conn, frame)
		//createTime := datamap["update_at"].(int64)
		//keeping.DataFlowDirection(channel, datamap, createTime)
	case 0x84:
		if frame.DataFlag == 0x13A0 {
			//多次卡充值响应
			datamap := onMeterCharge(conn, frame)
			// TODO
			log.Debug(channel, datamap)
		}
		if frame.DataFlag == 0x20A0 {
			// 设置囤积量和报警量响应
			datamap := onMeterAlarmMounts(conn, frame)
			// TODO
			log.Debug(channel, datamap)
		}
		if frame.DataFlag == 0x55AA {
			//主动上传（主服务器）
			//用户充值指令响应
			datamap := onMeterReport(conn, frame)
			// TODO
			log.Debug(channel, datamap)
		}
		if frame.DataFlag == 0x51AA {
			//备用地址主动上传
			// TODO

		}
	case 0xAA:
		//0x17A0
		//写阀门控制(开阀控制)响应
		//写阀门控制(关阀控制)响应
		datamap := onMeterValve(conn, frame)
		// TODO
		log.Debug(channel, datamap)
	default:
		log.Error("invalid message: %v", frame)
		isSucessed = false
		return
	}
	isSucessed = true
	return
}

func loopProcess(conn *gtcp.Conn) {
	//首先，处理表计主动上报信息
	// 84H 55AAH
	ok, channel := ProcessRead(conn, 5000*time.Millisecond)
	if !ok {
		// 超时
		// 未收到表计上报信息，主动关闭连接
		log.Warning(conn.RemoteAddr(), "report timeout, CLOSE connection")
		conn.Close()
		//返回，结束协程
		return
	}
	// 成功收到上报信息
	log.Info(conn.RemoteAddr(), channel, "report", ok)

	//循环执行
	//requst/responese
	for {
		//TODO
		//获取待执行指令
		//一条一条执行按顺序执行，
		//如没有指令则关闭连接、结束协程
		//指令示例
		request, err := GetMeterData(channel)
		log.Debug("%s send: %x", conn.RemoteAddr(), request)
		//发送表计
		if err != nil {
			log.Error(err)
			//指令编码错误
			//忽略当前指令
			//TODO
			//记录日志
			break
		} else {
			err := conn.Send(request)
			if err != nil {
				log.Error(err)
				//TODO
				//标记当前指令未能成功执行
				//记录日志
				//返回，结束协程
				return
			}

		}
		//处理响应
		log.Debug(conn.RemoteAddr(), "start read")
		ok, _ = ProcessRead(conn, 8000*time.Millisecond)
		if !ok {
			//TODO
			//标记当前指令未能成功执行
			//记录日志
			//返回，结束协程
			return
		}
		//延迟处理下一条指令
		time.Sleep(50 * time.Millisecond)
	}
}
