package commInterface

import (
	"messier/app/dao"
	"messier/app/util/common"
	"time"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/net/gtcp"
	"github.com/gogf/gf/os/glog"
)

type TcpClientInterfaceParam struct {
	IP       string `json:"ip"`
	Port     string `json:"port"`
	Timeout  int    `json:"timeout"`  //通信超时
	Interval int    `json:"interval"` //通信间隔
}

type CommunicationTcpClientTemplate struct {
	CommunicationBase
	Param TcpClientInterfaceParam `json:"param"` //接口参数
	Conn  *gtcp.Conn              `json:"-"`     //通信句柄
}

var CommunicationTcpClientMap = make([]*CommunicationTcpClientTemplate, 0)

func (c *CommunicationTcpClientTemplate) Open() bool {
	if c.Status != 1 {
		return false
	}

	conn, err := gtcp.NewConn(c.Param.IP+":"+c.Param.Port, 500*time.Millisecond)

	if err != nil {
		glog.Errorf("通信TCP客户端[%s]接口打开失败 %v", c.Name, err)
		c.Conn = nil
		return false
	}
	glog.Debugf("通信TCP客户端[%s]接口打开成功", c.Name)

	c.Conn = conn
	c.RunStatus = CommunicateOn
	return true
}

func (c *CommunicationTcpClientTemplate) Close() bool {
	if c.Conn != nil {
		err := c.Conn.Close()
		if err != nil {
			glog.Errorf("通信TCP客户端[%s]接口关闭失败 %v", c.Name, err)
			return false
		}
		glog.Debugf("通信TCP客户端[%s]接口关闭成功", c.Name)
	}
	return true
}

func (c *CommunicationTcpClientTemplate) WriteData(data []byte) ([]byte, error) {
	if c.Conn != nil {
		c.Conn.SetWriteDeadline(time.Now().Add(time.Duration(c.GetTimeOut()) * time.Second))
		cnt, err := c.Conn.Write(data)
		if err != nil {
			c.Reset()
			return emptyByte, err
		}
		time.Sleep(10 * time.Millisecond)
		c.Conn.SetWriteDeadline(time.Now().Add(time.Duration(c.GetTimeOut()) * time.Second))
		d := make([]byte, 0, len(data))
		cnt, err = c.Conn.Read(d)
		if err != nil {
			c.Reset()
			return emptyByte, err
		}
		return d[:cnt], nil
	} else {
		c.Open()
	}
	return emptyByte, nil
}

func (c *CommunicationTcpClientTemplate) ReadData(data []byte) int {

	if c.Conn != nil {
		c.Conn.SetWriteDeadline(time.Now().Add(time.Duration(c.GetTimeOut()) * time.Second))
		cnt, err := c.Conn.Read(data)
		if err != nil {
			c.Reset()
			return 0
		}
		return cnt
	}
	return 0
}

func (c *CommunicationTcpClientTemplate) GetName() string {
	return c.Name
}
func (c *CommunicationTcpClientTemplate) GetParamName() string {
	return c.Param.IP
}
func (c *CommunicationTcpClientTemplate) GetTimeOut() int {
	return c.Param.Timeout
}

func (c *CommunicationTcpClientTemplate) GetInterval() int {
	return c.Param.Interval
}

func (c *CommunicationTcpClientTemplate) GetType() int {
	return CommTypeTcpClient
}

func (c *CommunicationTcpClientTemplate) GetTypeName() string {
	return "TcpClient"
}

func (c *CommunicationTcpClientTemplate) GetId() uint {
	return c.Id
}

func (c *CommunicationTcpClientTemplate) UpdateName(name string) {
	c.Name = name
}

func (c *CommunicationTcpClientTemplate) Reset() {
	if c.RunStatus == CommunicateRetry {
		return
	}
	// 禁用
	if c.Status == 2 {
		return
	}
	c.RunStatus = CommunicateRetry
	for {
		if c.Open() {
			c.RunStatus = CommunicateOn
			return
		}
		time.Sleep(time.Second * time.Duration(c.GetTimeOut()))
	}
}

func ReadCommTcpClientInterfaceListFromDB() bool {

	commTcpClientInterfaceData, err := dao.GuardCommunication.GetsByType(common.GuardCommTcpClient)
	if err != nil {
		return false
	}
	for _, d := range commTcpClientInterfaceData {
		t := CommunicationTcpClientTemplate{
			CommunicationBase: CommunicationBase{
				Name:      d.Name,
				Type:      d.Type,
				Id:        uint(d.Id),
				Status:    d.Status,
				RunStatus: CommunicateOff,
			},
		}
		param := TcpClientInterfaceParam{}
		err = gconv.Scan(d.Param, &param)
		if err != nil {
			glog.Errorf("通信接口[Tcp客户端]通信接口格式化失败 %v", err)
			return false
		}
		t.Param = param
		CommunicationTcpClientMap = append(CommunicationTcpClientMap, &t)
	}
	glog.Debugf("打开通信接口[Tcp客户端]通信接口成功")
	return true
}
