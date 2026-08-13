package commInterface

import (
	"fmt"
	"messier/app/dao"
	"messier/app/util/common"
	"sync"
	"time"

	"github.com/gogf/gf/net/gtcp"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

// Iec104InterfaceParam IEC104接口参数
type Iec104InterfaceParam struct {
	IP       string `json:"ip"`
	Port     string `json:"port"`
	Timeout  int    `json:"timeout"`  // 通信超时
	Interval int    `json:"interval"` // 通信间隔
}

// CommunicationIec104Template IEC104通讯模板
type CommunicationIec104Template struct {
	CommunicationBase
	Param      Iec104InterfaceParam `json:"param"` // 接口参数
	conn       *gtcp.Conn           `json:"-"`     // TCP连接
	connecting bool                 // 连接中标志，防止重复连接
	mu         sync.Mutex           // 互斥锁，保护连接操作
}

var CommunicationIec104Map = make([]*CommunicationIec104Template, 0)

// testConnectivity 测试网络连通性
func (c *CommunicationIec104Template) testConnectivity() bool {
	if c.Param.IP == "" || c.Param.Port == "" {
		return false
	}

	address := fmt.Sprintf("%s:%s", c.Param.IP, c.Param.Port)
	timeout := time.Duration(c.GetTimeOut()) * time.Millisecond
	if timeout < time.Second {
		timeout = time.Second * 5 // 默认5秒超时
	}

	conn, err := gtcp.NewConn(address, timeout)
	if err != nil {
		glog.Warningf("通信IEC104[%s]接口网络连通性测试失败 %s: %v", c.Name, address, err)
		return false
	}
	defer conn.Close()

	glog.Infof("通信IEC104[%s]接口网络连通性测试成功 %s", c.Name, address)
	return true
}

// Open 打开IEC104连接
func (c *CommunicationIec104Template) Open() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.Status != 1 {
		glog.Warningf("通信IEC104[%s]接口状态为禁用，跳过连接", c.Name)
		return false
	}

	// 防止重复连接
	if c.connecting {
		glog.Debugf("通信IEC104[%s]接口正在连接中，跳过", c.Name)
		return false
	}

	// 如果已经连接，先关闭旧连接
	if c.conn != nil {
		glog.Debugf("通信IEC104[%s]接口已存在连接，先关闭", c.Name)
		c.Close()
	}

	c.connecting = true
	defer func() { c.connecting = false }()

	// 检查IP和端口配置
	if c.Param.IP == "" || c.Param.Port == "" {
		glog.Errorf("通信IEC104[%s]接口配置错误：IP=%s, Port=%s", c.Name, c.Param.IP, c.Param.Port)
		return false
	}

	glog.Infof("通信IEC104[%s]接口开始连接 %s:%s", c.Name, c.Param.IP, c.Param.Port)

	// 建立TCP连接
	address := fmt.Sprintf("%s:%s", c.Param.IP, c.Param.Port)
	timeout := time.Duration(c.GetTimeOut()) * time.Millisecond
	if timeout < time.Second {
		timeout = time.Second * 5
	}

	conn, err := gtcp.NewConn(address, timeout)
	if err != nil {
		glog.Errorf("通信IEC104[%s]接口连接失败 %v", c.Name, err)
		return false
	}

	c.conn = conn
	c.RunStatus = CommunicateOn

	glog.Infof("通信IEC104[%s]接口连接成功", c.Name)
	return true
}

// Close 关闭IEC104连接
func (c *CommunicationIec104Template) Close() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			glog.Errorf("通信IEC104[%s]接口关闭失败 %v", c.Name, err)
			return false
		}
		c.conn = nil
		glog.Debugf("通信IEC104[%s]接口关闭成功", c.Name)
	}
	return true
}

// WriteData 发送数据
func (c *CommunicationIec104Template) WriteData(data []byte) ([]byte, error) {
	glog.Debugf("通信IEC104[%s]接口发送数据 %s", c.Name, fmt.Sprintf("%02X", data))

	// 检查连接状态
	if c.conn == nil {
		glog.Warningf("通信IEC104[%s]接口未连接，尝试重新连接", c.Name)
		if !c.Open() {
			return emptyByte, fmt.Errorf("IEC104连接未建立且重连失败")
		}
	}

	// 检查连接是否仍然有效
	if c.conn == nil {
		return emptyByte, fmt.Errorf("IEC104连接未建立")
	}

	// 设置写超时
	timeout := time.Duration(c.GetTimeOut()) * time.Millisecond
	if timeout < time.Second {
		timeout = time.Second * 5
	}
	c.conn.SetWriteDeadline(time.Now().Add(timeout))

	// 发送数据并等待响应
	b, err := c.conn.SendRecv(data, -1)
	if err != nil {
		glog.Errorf("通信IEC104[%s]接口发送数据失败 %v", c.Name, err)
		// 没有数据响应时，会报错。
		c.Reset()
		return emptyByte, err
	}

	// 重置写超时
	c.conn.SetWriteDeadline(time.Time{})

	glog.Debugf("通信IEC104[%s]接口发送数据成功，收到响应: %X", c.Name, b)
	return b, nil
}

// ReadData 读取数据
func (c *CommunicationIec104Template) ReadData(data []byte) int {
	return 0
}

// GetName 获取接口名称
func (c *CommunicationIec104Template) GetName() string {
	return c.Name
}

// GetParamName 获取参数名称
func (c *CommunicationIec104Template) GetParamName() string {
	return c.Param.IP
}

// GetTimeOut 获取超时时间
func (c *CommunicationIec104Template) GetTimeOut() int {
	return c.Param.Timeout
}

// GetInterval 获取通信间隔
func (c *CommunicationIec104Template) GetInterval() int {
	return c.Param.Interval
}

// GetType 获取接口类型
func (c *CommunicationIec104Template) GetType() int {
	return CommTypeIec104
}

// GetTypeName 获取接口类型名称
func (c *CommunicationIec104Template) GetTypeName() string {
	return "Iec104"
}

// GetId 获取接口ID
func (c *CommunicationIec104Template) GetId() uint {
	return c.Id
}

// UpdateName 更新接口名称
func (c *CommunicationIec104Template) UpdateName(name string) {
	c.Name = name
}

// Reset 重置连接
func (c *CommunicationIec104Template) Reset() {
	if c.RunStatus == CommunicateRetry {
		glog.Debugf("通信IEC104[%s]接口已在重试中，跳过", c.Name)
		return
	}
	// 禁用
	if c.Status == 2 {
		glog.Debugf("通信IEC104[%s]接口已禁用，跳过重连", c.Name)
		return
	}

	c.RunStatus = CommunicateRetry
	glog.Infof("通信IEC104[%s]接口开始重连", c.Name)

	// 限制重试次数，避免无限重试
	maxRetries := 3
	retryCount := 0

	for retryCount < maxRetries {
		retryCount++
		glog.Infof("通信IEC104[%s]接口重连尝试 %d/%d", c.Name, retryCount, maxRetries)

		// 先关闭现有连接
		c.Close()

		if c.Open() {
			c.RunStatus = CommunicateOn
			glog.Infof("通信IEC104[%s]接口重连成功", c.Name)
			return
		}

		// 等待重试间隔，递增延迟
		retryInterval := time.Duration(retryCount*10) * time.Second // 10秒、20秒、30秒
		glog.Warningf("通信IEC104[%s]接口重连失败，%d秒后重试", c.Name, int(retryInterval.Seconds()))
		time.Sleep(retryInterval)
	}

	// 达到最大重试次数
	glog.Errorf("通信IEC104[%s]接口重连失败，已达到最大重试次数(%d)，停止重连", c.Name, maxRetries)
	c.RunStatus = CommunicateOff
}

// ReadCommIec104InterfaceListFromDB 从数据库读取IEC104接口列表
func ReadCommIec104InterfaceListFromDB() bool {
	commIec104InterfaceData, err := dao.GuardCommunication.GetsByType(common.GuardCommIec104)
	if err != nil {
		return false
	}
	for _, d := range commIec104InterfaceData {
		t := CommunicationIec104Template{
			CommunicationBase: CommunicationBase{
				Name:      d.Name,
				Type:      d.Type,
				Id:        uint(d.Id),
				Status:    d.Status,
				RunStatus: CommunicateOff,
			},
		}
		param := Iec104InterfaceParam{}
		err = gconv.Scan(d.Param, &param)
		if err != nil {
			glog.Errorf("通信接口[IEC104]通信接口格式化失败 %v", err)
			return false
		}
		t.Param = param
		CommunicationIec104Map = append(CommunicationIec104Map, &t)
	}
	glog.Debugf("打开通信接口[IEC104]通信接口成功")
	return true
}

// GetStatusInfo 获取接口状态信息
func (c *CommunicationIec104Template) GetStatusInfo() map[string]interface{} {
	status := map[string]interface{}{
		"id":          c.Id,
		"name":        c.Name,
		"type":        c.Type,
		"status":      c.Status,
		"runStatus":   c.RunStatus,
		"ip":          c.Param.IP,
		"port":        c.Param.Port,
		"timeout":     c.Param.Timeout,
		"interval":    c.Param.Interval,
		"isConnected": c.conn != nil,
		"lastError":   "",
	}

	return status
}

// DiagnoseConnection 诊断连接问题
func (c *CommunicationIec104Template) DiagnoseConnection() []string {
	var issues []string

	// 检查基本配置
	if c.Param.IP == "" {
		issues = append(issues, "IP地址未配置")
	}
	if c.Param.Port == "" {
		issues = append(issues, "端口未配置")
	}
	if c.Param.Timeout <= 0 {
		issues = append(issues, "超时时间未配置或配置错误")
	}

	// 检查连接状态
	if c.conn == nil {
		issues = append(issues, "TCP连接未建立")
	}

	// 检查运行状态
	switch c.RunStatus {
	case CommunicateOff:
		issues = append(issues, "接口处于离线状态")
	case CommunicateRetry:
		issues = append(issues, "接口正在重连中")
	}

	if len(issues) == 0 {
		issues = append(issues, "未发现明显问题")
	}

	return issues
}
