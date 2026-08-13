package nbe0923

import (
	"errors"
	"fmt"
	"time"

	"github.com/baiqingenergy/guards/internal/app/nb/nbconn"
)

//
const (
	SENDTIMEOUT = 5 * time.Second
	RECVTIMEOUT = 10 * time.Second
)

//数据标识
var (
	//默认密级密码
	DefaultPass = []byte{0x35, 0x33, 0x33, 0x33}
	//默认操作者
	DefaultOp = []byte{0x44, 0x44, 0x44, 0x44}

	//公共
	Flag301 = []byte{0x33, 0x33, 0x33, 0x33}
	Flag302 = []byte{0x33, 0x34, 0x33, 0x33}
	Flag303 = []byte{0x33, 0x35, 0x33, 0x33}
	Flag304 = []byte{0x33, 0x36, 0x33, 0x33}
	Flag305 = []byte{0x33, 0x37, 0x33, 0x33}
	Flag306 = []byte{0x33, 0x35, 0xC3, 0x33}
	Flag307 = []byte{0x34, 0x33, 0x33, 0x33}
	Flag308 = []byte{0x35, 0x33, 0x33, 0x33}
	Flag309 = []byte{0x36, 0x33, 0x33, 0x33}
	Flag310 = []byte{0x35, 0x33, 0x33, 0x33}
	Flag311 = []byte{0x35, 0x33, 0x33, 0x33}
	Flag312 = []byte{0x35, 0x33, 0x33, 0x33}
	Flag315 = []byte{0x3F, 0x34, 0x33, 0x37}
	Flag316 = []byte{0x38, 0x33, 0x33, 0x33}
	Flag317 = []byte{0x39, 0x33, 0x33, 0x33}

	//单相表
	Flag401 = []byte{0x33, 0x34, 0x34, 0x35}
	Flag402 = []byte{0x33, 0x34, 0x35, 0x35}
	Flag403 = []byte{0x33, 0x34, 0x36, 0x35}
	Flag404 = []byte{0x35, 0x33, 0xB3, 0x35}
	Flag405 = []byte{0x33, 0x33, 0x39, 0x35}

	//三相表
	Flag501 = []byte{0x33, 0x32, 0x34, 0x35}
	Flag502 = []byte{0x33, 0x32, 0x35, 0x35}
	Flag503 = []byte{0x33, 0x32, 0x36, 0x35}
	//Flag504 = []byte{0x33, 0x37, 0x36, 0x35}
	Flag504 = []byte{0x33, 0x32, 0x36, 0x35}
	Flag505 = []byte{0x33, 0x33, 0x39, 0x35}
	Flag506 = []byte{0x33, 0x34, 0x39, 0x35}
	Flag507 = []byte{0x33, 0x35, 0x39, 0x35}
	Flag508 = []byte{0x33, 0x36, 0x39, 0x35}
	Flag509 = []byte{0x33, 0x33, 0x36, 0x33}

	//年月日星期
	Flag601 = []byte{0x34, 0x34, 0x33, 0x37}
	//时分秒
	Flag602 = []byte{0x35, 0x34, 0x33, 0x37}
	//正向有功
	Flag611 = []byte{0x33, 0x33, 0x34, 0x33}
	Flag612 = []byte{0x33, 0x34, 0x34, 0x33}
	Flag613 = []byte{0x33, 0x35, 0x34, 0x33}
	Flag614 = []byte{0x33, 0x36, 0x34, 0x33}
	Flag615 = []byte{0x33, 0x37, 0x34, 0x33}

	//反向有功
	Flag621 = []byte{0x33, 0x33, 0x35, 0x33}
	Flag622 = []byte{0x33, 0x34, 0x35, 0x33}
	Flag623 = []byte{0x33, 0x35, 0x35, 0x33}
	Flag624 = []byte{0x33, 0x36, 0x35, 0x33}
	Flag625 = []byte{0x33, 0x37, 0x35, 0x33}
)

// 服务器 -> 表计
// 各类请求指令

// getMeterEp [3.1]读取总有功电量
func getMeterEp(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag301)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEp(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEp(channel)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)

	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEps [3.2]读取总有功尖电量
func getMeterEps(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag302)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEps(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEps(channel)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpa [3.3]读取总有功峰电量
func getMeterEpa(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag303)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpa(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpa(channel)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpb [3.4]读取总有功峰电量
func getMeterEpb(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag304)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpb(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpb(channel)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpc [3.5]读取总有功峰电量
func getMeterEpc(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag305)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpc(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpc(channel)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterBalance [3.6]读取剩余金额
func getMeterBalance(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag306)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterBalance(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterBalance(channel)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// addMeterBalance [3.7]远程售电 => 改为余额同步
// amount 充值金额（递增）=> 改为：同步余额，覆盖
func addMeterBalance(channel string, amount float64, pass []byte) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x04, Flag307)

	//04设置数据域
	//密级密码
	var buf []byte
	if pass == nil {
		buf = append(buf, DefaultPass...)
	} else {
		buf = append(buf, pass...)
	}

	//充值金额
	//TODO
	//小数点超过两位时，会忽略
	val := uint32(amount * 100)
	valBytes := uintValutToFourBytes(val)
	buf = append(buf, valBytes...)
	f.SetData(buf)
	return f.Bytes(), nil
}
func AddMeterBalance(channel string, conn *nbconn.Conn, amount float64, pass []byte) (value float64, err error) {
	request, err := addMeterBalance(channel, amount, pass)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data)
	return
}

// writeMeterBalance [3.7]余额同步	!!! 注意与 addMeterBalance 区分
// amount 余额（覆盖）
func writeMeterBalance(channel string, amount float64, pass []byte) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x04, Flag307)

	//04设置数据域
	//密级密码
	var buf []byte
	if pass == nil {
		buf = append(buf, DefaultPass...)
	} else {
		buf = append(buf, pass...)
	}

	//充值金额
	//TODO
	//小数点超过两位时，会忽略
	val := uint32(amount * 100)
	valBytes := uintValutToFourBytes(val)
	buf = append(buf, valBytes...)
	f.SetData(buf)
	return f.Bytes(), nil
}
func WriteMeterBalance(channel string, conn *nbconn.Conn, amount float64, pass []byte) (value float64, err error) {
	request, err := writeMeterBalance(channel, amount, pass)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data)
	return
}

// setMeterRate [3.8]设置复费率单价
// rateS （尖峰） 费率1？？？//TODO
// rateA （峰）
// rateB （谷）
// rateC （平）
func setMeterRate(channel string, rateS, rateA, rateB, rateC float64, pass []byte) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x04, Flag308)

	//04设置数据域
	//密级密码
	var buf []byte
	if pass == nil {
		buf = append(buf, DefaultPass...)
	} else {
		buf = append(buf, pass...)
	}
	//TODO
	//小数点超过两位时，会忽略
	//费率1
	val := uint32(rateS * 100)
	valBytes1 := uintValutToFourBytes(val)
	buf = append(buf, valBytes1...)
	//费率2
	val = uint32(rateA * 100)
	valBytes2 := uintValutToFourBytes(val)
	buf = append(buf, valBytes2...)
	//费率3
	val = uint32(rateB * 100)
	valBytes3 := uintValutToFourBytes(val)
	buf = append(buf, valBytes3...)
	//费率4
	val = uint32(rateC * 100)
	valBytes4 := uintValutToFourBytes(val)
	buf = append(buf, valBytes4...)

	f.SetData(buf)
	return f.Bytes(), nil
}
func SetMeterRate(channel string, conn *nbconn.Conn, rateS, rateA, rateB, rateC float64, pass []byte) (value float64, err error) {
	request, err := setMeterRate(channel, rateS, rateA, rateB, rateC, pass)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//含数据标识长度为0x14
	if len(frame.Data) == (0x14 - 4) {
		//返回细化解析
		value = 0.0
	} else {
		value = sBCDToValue(frame.Data)
	}

	return
}

// setMeterlimit [3.9]设置报警门限类参数
// maxBalance 允许囤积金额
// alarmAmount 报警金额
// credits 透支金额
// maxUu 过压
// maxIi 过流（是否乘倍率？？？//TODO）
// factor 倍率
func setMeterLimit(channel string, maxBalance, alarmAmount, credits, maxUu, maxIi, factor float64, pass []byte) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x04, Flag309)

	//04设置数据域
	//密级密码
	var buf []byte
	if pass == nil {
		buf = append(buf, DefaultPass...)
	} else {
		buf = append(buf, pass...)
	}
	//TODO
	//小数点超过位时，会忽略
	//允许囤积金额
	val := uint32(maxBalance * 100)
	valBytes1 := uintValutToFourBytes(val)
	buf = append(buf, valBytes1...)
	//报警金额
	val = uint32(alarmAmount * 100)
	valBytes2 := uintValutToFourBytes(val)
	buf = append(buf, valBytes2...)
	//透支金额
	val = uint32(credits * 100)
	valBytes3 := uintValutToFourBytes(val)
	buf = append(buf, valBytes3...)
	//过压
	val = uint32(maxUu * 10)
	valBytes4 := uintValutToFourBytes(val)
	buf = append(buf, valBytes4...)
	//过流
	val = uint32(maxIi * 1000)
	valBytes5 := uintValutToFourBytes(val)
	buf = append(buf, valBytes5...)
	//倍率
	val = uint32(factor)
	valBytes6 := uintValutToFourBytes(val)
	buf = append(buf, valBytes6...)

	f.SetData(buf)
	return f.Bytes(), nil
}
func SetMeterLimit(channel string, conn *nbconn.Conn, maxBalance, alarmAmount, credits, maxUu, maxIi, factor float64, pass []byte) (value float64, err error) {
	request, err := setMeterLimit(channel, maxBalance, alarmAmount, credits, maxUu, maxIi, factor, pass)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//含数据标识长度为0x1C
	if len(frame.Data) == (0x1C - 4) {
		//TODO
		//返回细化解析
		value = 0.0
	} else {
		value = sBCDToValue(frame.Data)
	}

	return
}

// clearMeter [3.10]电表清零
func clearMeter(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x1A, Flag310)

	//04设置数据域
	f.SetData([]byte{0x34, 0x89, 0x67, 0x45})

	return f.Bytes(), nil
}
func ClearMeter(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := clearMeter(channel)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 10
	return
}

// setMeterPower [3.11]远程拉闸、 [3.12]远程合闸
// cmd 控制命令
//    off：拉闸（断电）
//    on：合闸（送电）
func setMeterPower(channel string, cmd string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	var data []byte
	//分类
	if cmd == "off" {
		data = []byte{0x34, 0x89, 0x67, 0x45,
			0x4D,
			0x33, 0x47, 0x77, 0x3B, 0x3A, 0x44, 0x3C}
	} else if cmd == "on" {
		data = []byte{0x34, 0x89, 0x67, 0x45,
			0x4E,
			0x33, 0x47, 0x77, 0x3B, 0x3A, 0x44, 0x3C}
	} else {
		return nil, errors.New("unknown command")
	}
	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x1C, Flag311)

	//04设置数据域

	f.SetData(data)

	return f.Bytes(), nil
}
func SetMeterPower(channel string, conn *nbconn.Conn, cmd string) (value float64, err error) {
	request, err := setMeterPower(channel, cmd)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//数据解析
	// float64！！！
	// 1：合闸
	// 2：拉闸
	// -1：错误
	if len(frame.Data) == 1 {
		if frame.Data[0] == 0x4E {
			value = 1
		}
		if frame.Data[0] == 0x4D {
			value = 0
		}
	} else {
		value = -1
	}
	return
}

//setDateTime [3.15]设置时间和日期
func setDateTime(channel string, t time.Time, pass []byte, op []byte) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x14, Flag315)

	//04设置数据域

	//密级密码
	var buf []byte
	if pass == nil || (len(pass) != 4) {
		//为空，或长度不等于4
		buf = append(buf, DefaultPass...)
	} else {
		buf = append(buf, pass...)
	}
	//操作者代码
	if op == nil || (len(op) != 4) {
		//为空，或长度不等于4
		buf = append(buf, DefaultOp...)
	} else {
		op = append(buf, op...)
	}

	//日期时间编码
	var data []byte
	//秒
	data = append(data, uint8ValueTosBCD(uint8(t.Second())))
	//分
	data = append(data, uint8ValueTosBCD(uint8(t.Minute())))
	//时
	data = append(data, uint8ValueTosBCD(uint8(t.Hour())))
	//星期
	data = append(data, uint8ValueTosBCD(uint8(t.Weekday())))
	//日
	data = append(data, uint8ValueTosBCD(uint8(t.Day())))
	//月
	data = append(data, uint8ValueTosBCD(uint8(t.Month())))
	//年
	data = append(data, uint8ValueTosBCD(uint8(t.Year()-2000)))

	buf = append(buf, data...)
	f.SetData(buf)

	return f.Bytes(), nil
}
func SetDateTime(channel string, conn *nbconn.Conn, t time.Time, pass []byte, op []byte) (value float64, err error) {
	request, err := setDateTime(channel, t, pass, op)
	if err != nil {
		return
	}
	log.Debug("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//TODO
	//数据解析
	// float64！！！
	// 1：成功
	// -1：失败
	log.Debug("frame.data:%x", frame.Data)
	return
}
func SetDateTime2(channel string, conn *nbconn.Conn, t time.Time, pass []byte, op []byte) (value float64, err error, send []byte, recv []byte) {
	send, err = setDateTime(channel, t, pass, op)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), send)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, send, SENDTIMEOUT)
	if err != nil {
		return
	}
	recv, frame, err := RecvNbe0923FrameWithTimeout2(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//TODO
	//数据解析
	// float64！！！
	// 1：成功
	// -1：失败
	log.Debugf("frame.data:%x", frame.Data)
	return
}

//setHeartbeat [3.16]设置心跳
func setHeartbeat(channel string, du uint8, pass []byte) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x04, Flag316)

	//04设置数据域

	//密级密码
	var buf []byte
	if pass == nil || (len(pass) != 4) {
		//为空，或长度不等于4
		buf = append(buf, DefaultPass...)
	} else {
		buf = append(buf, pass...)
	}

	//心跳间隔（分钟）
	//data := intValueTosBCD(du)
	// if len(data) > 2 {
	// 	return nil, errors.New("heartbeat interval over limit")
	// }
	if du > 60 {
		return nil, errors.New("heartbeat interval over limit")
	}
	buf = append(buf, uint8ValueTosBCD(du))
	buf = append(buf, 0x33)
	f.SetData(buf)

	return f.Bytes(), nil
}
func SetHeartbeat(channel string, conn *nbconn.Conn, du uint8, pass []byte) (value float64, err error) {

	request, err := setHeartbeat(channel, du, pass)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//TODO
	//数据解析
	// float64！！！
	// 1：成功
	// 0：通讯失败
	// -1：失败
	if frame.Function == 0x84 {
		value = 1
	} else {
		value = -1
	}
	return
}

//setIpAndPort  [3.16]设置IP和地址
func setIpAndPort(channel string, str string, pass []byte) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x04, Flag317)

	//04设置数据域

	//密级密码
	var buf []byte
	if pass == nil || (len(pass) != 4) {
		//为空，或长度不等于4
		buf = append(buf, DefaultPass...)
	} else {
		buf = append(buf, pass...)
	}

	var data []byte
	for _, v := range str {
		data = append(data, byte(uint8(v)+0x33))
	}

	buf = append(buf, data...)
	f.SetData(buf)

	return f.Bytes(), nil
}
func SetIpAndPort(channel string, conn *nbconn.Conn, str string, pass []byte) (value float64, err error) {

	request, err := setIpAndPort(channel, str, pass)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//TODO
	//数据解析
	// float64！！！
	// 1：成功
	// 0：通讯失败
	// -1：失败
	if frame.Function == 0x84 {
		value = 1
	} else {
		value = -1
	}
	return
}
func SetIpAndPort2(channel string, conn *nbconn.Conn, str string, pass []byte) (value float64, err error, send []byte, recv []byte) {

	send, err = setIpAndPort(channel, str, pass)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), send)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, send, SENDTIMEOUT)
	if err != nil {
		return
	}
	recv, frame, err := RecvNbe0923FrameWithTimeout2(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//TODO
	//数据解析
	// float64！！！
	// 1：成功
	// 0：通讯失败
	// -1：失败
	if frame.Function == 0x84 {
		value = 1
	} else {
		value = -1
	}
	return
}

//getDayFreeze  [3.17]获取日冻结数据
func getDayFreeze(channel string, d uint8) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	var flag []byte
	if d > 31 {
		return nil, errors.New("Day over limit")
	}
	flag = append(flag, 0x33+d)
	flag = append(flag, []byte{0x43, 0x39, 0x38}...)
	if len(flag) != 4 {
		return nil, errors.New("Day over limit")
	}
	f.SetFuncAndDataFlag(0x11, flag)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetDayFreeze(channel string, conn *nbconn.Conn, d uint8) (freezeKwh [5]float64, err error) {
	request, err := getDayFreeze(channel, d)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//响应控制字检查
	if frame.Function == 0xd1 {
		//等于 0xd1
		err = errors.New("Day over limit")
		return
	}

	//响应数据长度检查
	//数据标识4字节 + 5* 4字节（每字段） = 24字节
	//必须
	if frame.Length != 0x18 {
		//不等于 0x18
		log.Error("response data length must euqal 0x18, but ret is:%x", frame.Length)
		err = errors.New("response data length must euqal 0x18")
		return
	}
	//数据解析
	//AB 89 67 45 	AB 89 67 45 	AB 89 67 45 	AB 89 67 45 	AB 89 67 45
	//总用量、		尖段用量、		峰段用量、		平段用量、		谷段用量
	//123456.78、	123456.78、		123456.78、		123456.78、		123456.78
	freezeKwh[0] = sBCDToValue(frame.Data[:4]) / 100
	freezeKwh[1] = sBCDToValue(frame.Data[4:4+4]) / 100
	freezeKwh[2] = sBCDToValue(frame.Data[8:8+4]) / 100
	freezeKwh[3] = sBCDToValue(frame.Data[12:12+4]) / 100
	freezeKwh[4] = sBCDToValue(frame.Data[16:]) / 100
	//log.Debugf("freeze kwh, t:%0.2f s:%0.2f a:%0.2f b:%0.2f c:%0.2f", freezeKwh[0], freezeKwh[1], freezeKwh[2], freezeKwh[3], freezeKwh[4])
	return
}

//4 单相表功能
// getSingleMeterU [4.1]读取电压
func getSingleMeterUu(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag401)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetSingleMeterUu(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getSingleMeterUu(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 10
	return
}
func GetSingleMeterUu2(channel string, conn *nbconn.Conn) (value float64, err error, send []byte, recv []byte) {
	send, err = getSingleMeterUu(channel)
	if err != nil {
		return
	}
	//log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), send)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, send, SENDTIMEOUT)
	if err != nil {
		return
	}
	recv, frame, err := RecvNbe0923FrameWithTimeout2(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 10
	return
}

// getSingleMeterIi [4.2]读取电流
func getSingleMeterIi(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag402)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetSingleMeterIi(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getSingleMeterIi(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 1000
	return
}
func GetSingleMeterIi2(channel string, conn *nbconn.Conn) (value float64, err error, send []byte, recv []byte) {
	send, err = getSingleMeterIi(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), send)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, send, SENDTIMEOUT)
	if err != nil {
		return
	}
	recv, frame, err := RecvNbe0923FrameWithTimeout2(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 1000
	return
}

// getSingleMeterPp [4.3]读取功率
func getSingleMeterPp(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag403)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetSingleMeterPp(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getSingleMeterPp(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 10
	return
}

// getSingleMeterFf [4.4]读取频率
func getSingleMeterFf(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag404)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetSingleMeterFf(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getSingleMeterFf(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getSingleMeterPf [4.5]读取功率因数
func getSingleMeterPf(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag405)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetSingleMeterPf(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getSingleMeterPf(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 1000
	return
}

//5 三相表功能
// getThreeMeterU [5.1]读取三相电压
func getThreeMeterU(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag501)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterU(channel string, conn *nbconn.Conn) (Ua, Ub, Uc float64, err error) {
	request, err := getThreeMeterU(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//校验
	if len(frame.Data) == 6 {
		Ua = sBCDToValue(frame.Data[0:2]) / 10
		Ub = sBCDToValue(frame.Data[2:4]) / 10
		Uc = sBCDToValue(frame.Data[4:]) / 10
	} else {
		err = errors.New(fmt.Sprintf("wrong frame data:%x", frame.Data))
	}
	return
}
func GetThreeMeterU2(channel string, conn *nbconn.Conn) (Ua, Ub, Uc float64, err error, send []byte, recv []byte) {
	send, err = getThreeMeterU(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), send)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, send, SENDTIMEOUT)
	if err != nil {
		return
	}
	recv, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//校验
	if len(frame.Data) == 6 {
		Ua = sBCDToValue(frame.Data[0:2]) / 10
		Ub = sBCDToValue(frame.Data[2:4]) / 10
		Uc = sBCDToValue(frame.Data[4:]) / 10
	} else {
		err = errors.New(fmt.Sprintf("wrong frame data:%x", frame.Data))
	}
	return
}

// getThreeMeterI [5.2]读取三相电流
func getThreeMeterI(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag502)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterI(channel string, conn *nbconn.Conn) (Ia, Ib, Ic float64, err error) {
	request, err := getThreeMeterI(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout2(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//校验
	if len(frame.Data) == 9 {
		Ia = sBCDToValue(frame.Data[0:3]) / 1000
		Ib = sBCDToValue(frame.Data[3:6]) / 1000
		Ic = sBCDToValue(frame.Data[6:]) / 1000
	} else {
		err = errors.New(fmt.Sprintf("wrong frame data:%x", frame.Data))
	}
	return
}

func GetThreeMeterI2(channel string, conn *nbconn.Conn) (Ia, Ib, Ic float64, err error, send []byte, recv []byte) {
	send, err = getThreeMeterI(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), send)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, send, SENDTIMEOUT)
	if err != nil {
		return
	}
	recv, frame, err := RecvNbe0923FrameWithTimeout2(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//校验
	if len(frame.Data) == 9 {
		Ia = sBCDToValue(frame.Data[0:3]) / 1000
		Ib = sBCDToValue(frame.Data[3:6]) / 1000
		Ic = sBCDToValue(frame.Data[6:]) / 1000
	} else {
		err = errors.New(fmt.Sprintf("wrong frame data:%x", frame.Data))
	}
	return
}

// getThreeMeterP [5.3]读取三相有功功率
func getThreeMeterP(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag503)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterP(channel string, conn *nbconn.Conn) (P, Pa, Pb, Pc float64, err error) {
	request, err := getThreeMeterP(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//校验
	if len(frame.Data) == 12 {
		P = sBCDToValue(frame.Data[0:3]) / 10000
		Pa = sBCDToValue(frame.Data[3:6]) / 10000
		Pb = sBCDToValue(frame.Data[6:9]) / 10000
		Pc = sBCDToValue(frame.Data[9:]) / 10000
	} else {
		err = errors.New(fmt.Sprintf("wrong frame data:%x", frame.Data))
	}
	return
}

// getThreeMeterQ [5.4]读取三相无功功率
func getThreeMeterQ(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag504)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterQ(channel string, conn *nbconn.Conn) (Q, Qa, Qb, Qc float64, err error) {
	request, err := getThreeMeterQ(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}

	//校验
	if len(frame.Data) == 12 {
		Q = sBCDToValue(frame.Data[0:3]) / 10000
		Qa = sBCDToValue(frame.Data[3:6]) / 10000
		Qb = sBCDToValue(frame.Data[6:9]) / 10000
		Qc = sBCDToValue(frame.Data[9:]) / 10000
	} else {
		err = errors.New(fmt.Sprintf("wrong frame data:%x", frame.Data))
	}
	return
}

// getThreeMeterPf [5.5]读取总功率因数
func getThreeMeterPf(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag505)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterPf(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getThreeMeterPf(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 1000
	return
}

// getThreeMeterPfa [5.6]读取A相功率因数
func getThreeMeterPfa(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag506)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterPfa(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getThreeMeterPfa(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 1000
	return
}

// getThreeMeterPfb [5.7]读取B相功率因数
func getThreeMeterPfb(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag507)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterPfb(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getThreeMeterPfb(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 1000
	return
}

// getThreeMeterPfc [5.8]读取C相功率因数
func getThreeMeterPfc(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag508)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterPfc(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getThreeMeterPfc(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 1000
	return
}

// getThreeMeterKVarh [5.9]读取总无功电量
func getThreeMeterKVarh(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag509)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetThreeMeterKVarh(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getThreeMeterKVarh(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getYyMmDdWw 年月日星期
func getYyMmDdWw(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag601)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetYyMmDdWw(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getYyMmDdWw(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data)
	return
}

// getHhMmSs 时分秒
func getHhMmSs(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag602)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetHhMmSs(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getHhMmSs(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data)
	return
}

// getMeterEpp [6.11]读取正向有功电量
func getMeterEpp(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag611)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpp(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpp(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)

	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpps [6.12]读取正向有功尖电量
func getMeterEpps(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag612)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpps(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpps(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEppa [6.13]读取正向有功峰电量
func getMeterEppa(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag613)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEppa(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEppa(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEppb [6.14]读取正向有功平电量
func getMeterEppb(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag614)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEppb(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEppb(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEppc [6.15]读取正向有功谷电量
func getMeterEppc(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag615)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEppc(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEppc(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpn [6.21]读取反向有功电量
func getMeterEpn(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag621)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpn(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpn(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)

	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpns [6.22]读取反向有功尖电量
func getMeterEpns(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag622)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpns(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpns(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpna [6.23]读取反向有功峰电量
func getMeterEpna(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag623)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpna(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpna(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpnb [6.24]读取反向有功平电量
func getMeterEpnb(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag624)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpnb(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpnb(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}

// getMeterEpnc [6.25]读取反向有功谷电量
func getMeterEpnc(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbe0923Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x11, Flag625)

	//04设置数据域
	//null

	return f.Bytes(), nil
}
func GetMeterEpnc(channel string, conn *nbconn.Conn) (value float64, err error) {
	request, err := getMeterEpnc(channel)
	if err != nil {
		return
	}
	log.Debugf("%s @ %s send: %x", channel, conn.RemoteAddr(), request)
	//发送表计
	err = SendNbe0923FrameWithTimeout(conn, request, SENDTIMEOUT)
	if err != nil {
		return
	}
	_, frame, err := RecvNbe0923FrameWithTimeout(conn, RECVTIMEOUT, true)
	if err != nil {
		return
	}
	//TODO
	//校验
	value = sBCDToValue(frame.Data) / 100
	return
}
