package commInterface

import (
	"messier/app/dao"
	"messier/app/util/common"
	"time"

	"github.com/gogf/gf/encoding/gbinary"
	"github.com/robinson/gos7"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/os/glog"
)

type S7InterfaceParam struct {
	IP       string `json:"ip"`       // IP地址
	Timeout  int    `json:"timeout"`  //通信超时
	Interval int    `json:"interval"` //通信间隔
	Rack     int    `json:"rack"`     // 机架号
	Slot     int    `json:"slot"`     // 插槽号
}

//

type CommunicationS7Template struct {
	CommunicationBase
	Param S7InterfaceParam       `json:"param"` //接口参数
	Conn  *gos7.TCPClientHandler `json:"-"`     //通信句柄
	Cache chan []byte
}

var CommunicationS7Map = make([]*CommunicationS7Template, 0)

func (c *CommunicationS7Template) Open() bool {
	if c.Status != 1 {
		return false
	}

	c.Cache = make(chan []byte, 1024)
	handler := gos7.NewTCPClientHandler(c.Param.IP, c.Param.Rack, c.Param.Slot)
	handler.Timeout = time.Duration(c.GetTimeOut()) * time.Millisecond
	handler.IdleTimeout = 1 * time.Hour
	err := handler.Connect()
	if err != nil {
		glog.Errorf("通信S7客户端[%s]接口打开失败 %v", c.Name, err)
		c.Conn = nil
		return false
	}
	glog.Debugf("通信S7客户端[%s]接口打开成功", c.Name)

	c.Conn = handler
	c.RunStatus = CommunicateOn
	return true
}

func (c *CommunicationS7Template) Close() bool {
	if c.Conn != nil {
		err := c.Conn.Close()
		if err != nil {
			glog.Errorf("通信TCP客户端[%s]接口关闭失败 %v", c.Name, err)
			return false
		}
		glog.Debugf("通信S7客户端[%s]接口关闭成功", c.Name)
	}
	return true
}

// WriteData
// 写数据 地址位[1位] 功能位[1位 06] 写开始地址[2位] 真实数据
// 读数据 地址位[1位] 功能位[1位 03] 读开始地址[2位] 读数据长度[2位]
// TODO 待研究 要想对变量赋值，必须先读取变量数组，然后在把要写入的值设置到缓存，最后在写到plc
func (c *CommunicationS7Template) WriteData(data []byte) ([]byte, error) {
	if len(data) < 3 {
		return emptyByte, nil
	}
	if c.Conn != nil && c.RunStatus == CommunicateOn {
		addr := gconv.Int(data[0])
		f := data[1]
		switch f {
		case 0x81: // 读取I区(输入)
			if len(data) < 6 {
				return emptyByte, nil
			}
			start := gbinary.BeDecodeToInt(data[2:4])
			size := gbinary.BeDecodeToInt(data[4:6])
			t := make([]byte, size)
			err := gos7.NewClient(c.Conn).AGReadEB(start, size, t)
			if err != nil {
				glog.Debugf("s7 communication read I area offset %v,size:%v,err:%v", start, size, err)
				c.Reset()
				return emptyByte, err
			}
			return append(data[:6], t...), nil

		case 0x82: // 读取Q区(输出)
			if len(data) < 6 {
				return emptyByte, nil
			}
			start := gbinary.BeDecodeToInt(data[2:4])
			size := gbinary.BeDecodeToInt(data[4:6])
			t := make([]byte, size)
			err := gos7.NewClient(c.Conn).AGReadAB(start, size, t)
			if err != nil {
				glog.Debugf("s7 communication read Q area offset %v,size:%v,err:%v", start, size, err)
				c.Reset()
				return emptyByte, err
			}
			return append(data[:6], t...), nil

		case 0x83: // 读取M区(内部标记)
			if len(data) < 6 {
				return emptyByte, nil
			}
			start := gbinary.BeDecodeToInt(data[2:4])
			size := gbinary.BeDecodeToInt(data[4:6])
			t := make([]byte, size)
			err := gos7.NewClient(c.Conn).AGReadMB(start, size, t)
			if err != nil {
				glog.Debugf("s7 communication read M area offset %v,size:%v,err:%v", start, size, err)
				c.Reset()
				return emptyByte, err
			}
			return append(data[:6], t...), nil

		case 0x93: // 写M区(内部标记)
			if len(data) < 4 {
				return emptyByte, nil
			}
			start := gbinary.BeDecodeToInt(data[2:4])
			buf := data[4:]
			err := gos7.NewClient(c.Conn).AGWriteMB(start, len(buf), buf)
			if err != nil {
				glog.Debugf("s7 communication write M area offset %v,err:%v", start, err)
				c.Reset()
				return emptyByte, err
			}
			return data, nil

		case 0x03: // 读取DB区
			if len(data) < 6 {
				return emptyByte, nil
			}
			start := gbinary.BeDecodeToInt(data[2:4])
			size := gbinary.BeDecodeToInt(data[4:6])
			t := make([]byte, size)
			err := gos7.NewClient(c.Conn).AGReadDB(addr, start, size, t)
			if err != nil {
				glog.Debugf("s7 communication read offset %v,size:%v,err:%v", start, size, err)
				c.Reset()
				return emptyByte, err
			}
			return append(data[:6], t...), nil

		case 0x06: // 写DB区
			if len(data) < 4 {
				return emptyByte, nil
			}
			start := gbinary.BeDecodeToInt(data[2:4])
			buf := data[4:]
			err := gos7.NewClient(c.Conn).AGWriteDB(addr, start, len(buf), buf)
			if err != nil {
				c.Reset()
				return emptyByte, err
			}
			return data, nil

		default:
			return emptyByte, nil
		}
	} else {
		c.Reset()
	}
	return emptyByte, nil
}

func (c *CommunicationS7Template) ReadData(data []byte) int {
	if c.Conn != nil {
		v := <-c.Cache
		copy(data, v)
		return len(v)
	}
	return 0
}

func (c *CommunicationS7Template) GetName() string {
	return c.Name
}
func (c *CommunicationS7Template) GetParamName() string {
	return c.Param.IP
}
func (c *CommunicationS7Template) GetTimeOut() int {
	return c.Param.Timeout
}

func (c *CommunicationS7Template) GetInterval() int {
	return c.Param.Interval
}

func (c *CommunicationS7Template) GetType() int {
	return CommTypeS7
}

func (c *CommunicationS7Template) GetTypeName() string {
	return "S7"
}

func (c *CommunicationS7Template) GetId() uint {
	return c.Id
}

func (c *CommunicationS7Template) UpdateName(name string) {
	c.Name = name
}

// 之前的时候，为何两次失败，还会走这里呢?
func (c *CommunicationS7Template) Reset() {
	if c.RunStatus == CommunicateRetry {
		return
	}
	// 禁用
	if c.Status == 2 {
		return
	}
	c.RunStatus = CommunicateRetry
	c.Close()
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

func ReadCommS7InterfaceListFromDB() bool {

	commS7InterfaceData, err := dao.GuardCommunication.GetsByType(common.GuardCommS7)
	if err != nil {
		return false
	}
	for _, d := range commS7InterfaceData {
		t := CommunicationS7Template{
			CommunicationBase: CommunicationBase{
				Name:      d.Name,
				Type:      d.Type,
				Id:        uint(d.Id),
				Status:    d.Status,
				RunStatus: CommunicateOff,
			},
		}
		param := S7InterfaceParam{}
		err = gconv.Scan(d.Param, &param)
		if err != nil {
			glog.Errorf("通信接口[S7客户端]通信接口格式化失败 %v", err)
			return false
		}
		t.Param = param
		CommunicationS7Map = append(CommunicationS7Map, &t)
	}
	glog.Debugf("打开通信接口[S7客户端]通信接口成功")
	return true
}
