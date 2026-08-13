package mqttV5

import (
	"context"
	"crypto/md5"
	"fmt"
	"messier/app/iot/guard/device"
	"messier/app/iot/guard/eventBus"
	"messier/app/util/communication"
	"messier/app/util/lost_data"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"baiqingenergy.com/bqComponent/bq-mq/mqtt5"
	"github.com/eclipse/paho.golang/paho"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/os/gctx"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
	"github.com/robfig/cron"
)

// 全局优雅关闭控制
var (
	shutdownChan = make(chan os.Signal, 1)
	shutdownOnce sync.Once
	ExitChan     = make(chan bool, 1)
)

// InitGracefulShutdown 初始化优雅关闭机制
func InitGracefulShutdown() {
	// 监听系统信号
	signal.Notify(shutdownChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		<-shutdownChan
		GracefulShutdown()
		ExitChan <- true
	}()
}

// GracefulShutdown 优雅关闭所有MQTT连接
func GracefulShutdown() {
	shutdownOnce.Do(func() {
		// 关闭所有MQTT客户端
		var wg sync.WaitGroup
		for _, gw := range ReportServiceGWList {
			if gw != nil && gw.Enable {
				wg.Add(1)
				go func(g *ReportServiceGW) {
					defer wg.Done()
					g.gracefulClose(gctx.New())
				}(gw)
			}
		}

		// 等待所有客户端关闭完成
		wg.Wait()
	})
}

// gracefulClose 优雅关闭单个MQTT客户端
func (c *ReportServiceGW) gracefulClose(ctx context.Context) {
	if c == nil || !c.Enable {
		return
	}

	// 1. 停止连接监控
	if c.stopChan != nil {
		close(c.stopChan)
	}

	// 2. 发送断开连接消息到MQTT服务器
	if c.Client != nil {
		// 优雅断开连接
		err := c.Client.Close()
		if err != nil {
			glog.Errorf("MQTT Client[%s] graceful shutdown failed: %v", c.Param.ClientID, err)
		} else {
			glog.Debugf("MQTT Client[%s] gracefully disconnected", c.Param.ClientID)
		}
	}

	// 3. 停止定时任务
	if c.Param.Cron != nil {
		c.Param.Cron.Stop()
	}

	// 停止所有相关goroutine
	if c.stopChan != nil {
		close(c.stopChan)
	}

	// 4. 清理状态
	c.Enable = false
	c.Client = nil

	glog.Debugf("MQTT Client[%s] graceful shutdown completed", c.Param.ClientID)
}

// sendDisconnectMessage 发送断开连接消息

type Param struct {
	DataTopic    string       `json:"dataTopic"`
	ControlTopic string       `json:"controlTopic"`
	ClientID     string       `json:"clientID"`
	Client       *paho.Client `json:"-"`
	Cron         *cron.Cron   `json:"-"`
	Chan         chan string  `json:"-"`
}

type ReportNode struct {
	CollectionId int
	CommId       int
	Name         string
	CommStatus   string
	ReportErrCnt int `json:"-"`
	ReportStatus string
}

// ReportServiceGW 上报网关参数结构体
type ReportServiceGW struct {
	Id           uint            `json:"id"`
	ServiceName  string          `json:"serviceName"`
	IP           string          `json:"ip"`
	Port         string          `json:"port"`
	UserName     string          `json:"userName"`
	Password     string          `json:"password"`
	Status       int             `json:"status"`
	Protocol     string          `json:"protocol"`
	Interval     int             `json:"interval"`
	Param        Param           `json:"param"`
	ReportStatus string          `json:"reportStatus"`
	ReportTime   int             `json:"reportTime"`
	ReportErrCnt int             `json:"reportErrCnt"`
	Enable       bool            `json:"-"`
	NodeList     []*ReportNode   `json:"-"`
	Lock         sync.Mutex      `json:"-"`
	Ctx          context.Context `json:"-"`
	Client       *mqtt5.Client   `json:"-"`
	// 新增字段用于连接管理
	stopChan chan bool `json:"-"`
	//lastConnectTime time.Time `json:"-"`
}

type ReportServiceParam []*ReportServiceGW

var ReportServiceGWList = make(ReportServiceParam, 0)

func Append(data *ReportServiceGW) error {
	data.Ctx = gctx.New()
	// 初始化新增字段
	//data.stopChan = make(chan bool, 1)

	ReportServiceGWList = append(ReportServiceGWList, data)
	if data.Status == 1 && data.Enable == false {
		err := data.connect()
		if err != nil {
			return err
		}
		data.Enable = true
	}
	go data.monitorConnection()
	return nil
}

func Remove(id uint) error {
	exist := false
	for i, gw := range ReportServiceGWList {
		if gw.Id == id {
			gw.closeClient()
			// 停止连接监控
			if gw.stopChan != nil && gw.Status == 1 {
				close(gw.stopChan)
			}
			if gw.Param.Cron != nil {
				gw.Param.Cron.Stop()
			}
			ReportServiceGWList = append(ReportServiceGWList[:i], ReportServiceGWList[i+1:]...)
			exist = true
		}
	}
	if !exist {
		return gerror.New("上报节点找不到")
	}
	return nil
}

func Modify(data *ReportServiceGW) error {
	data.Ctx = gctx.New()
	exist := false
	for _, gw := range ReportServiceGWList {
		if gw.Id == data.Id {
			if gw.Enable == true {
				gw.Enable = false
				gw.closeClient()
				// 停止连接监控
				if gw.stopChan != nil && gw.Status == 1 {
					close(gw.stopChan)
				}
				if gw.Param.Cron != nil {
					gw.Param.Cron.Stop()
				}
			}
			gw.IP = data.IP
			gw.Port = data.Port
			gw.Status = data.Status
			gw.ServiceName = data.ServiceName
			gw.Param = data.Param
			gw.UserName = data.UserName
			gw.Password = data.Password
			if gw.Status == 1 {
				err := gw.connect()
				if err != nil {
					return gerror.New("mqtt服务未连接成功，请检查配置或者mqtt服务是否启动")
				}
				// 重新启动连接监控
				gw.stopChan = make(chan bool, 1)
				go gw.monitorConnection()
			}

			gw.Enable = true
			exist = true
		}
	}
	if !exist {
		return gerror.New("上报节点不存在")
	}
	return nil
}

func UpdateStatus(gwId uint, status int) error {
	exist := false
	for _, gw := range ReportServiceGWList {
		if gw.Id == gwId {
			gw.Status = status
			switch status {
			case 1:
				// 由关变成开
				err := gw.connect()
				if err != nil {
					return err
				}
				gw.Enable = true
				// 启动连接监控
				gw.stopChan = make(chan bool, 1)
				go gw.monitorConnection()
			case 2:
				// 由开变成关
				gw.closeClient()
				// 停止连接监控
				if gw.stopChan != nil {
					close(gw.stopChan)
				}
				if gw.Param.Cron != nil {
					gw.Param.Cron.Stop()
				}
				gw.Enable = false
			}
			exist = true
		}
	}
	if !exist {
		return gerror.New("上报节点找不到")
	}
	return nil
}

// 连接Mqtt网关
func (c *ReportServiceGW) connect() error {
	subName := []string{
		fmt.Sprintf("theme/device/control/%v/req", c.Param.ClientID),
	}

	cfg := &mqtt5.Config{
		ServerURL: fmt.Sprintf("tcp://%v:%v", c.IP, c.Port),
		KeepAlive: 60,
		ClientID:  c.Param.ClientID,
		SubTopic:  subName,
		Qos:       2,
		UserName:  c.UserName,
		Password:  c.Password,
	}

	client, err := mqtt5.InitConfig(c.Ctx, cfg, f)
	if err != nil {
		glog.Error(err)
		return err
	}

	client.OnConnectionUp(subName, 2)

	err = client.Connect()
	if err != nil {
		glog.Errorf("MQTT Client[%s] connect failed: %v", c.Param.ClientID, err)
		return err
	}

	c.Client = client
	c.Enable = true
	//c.lastConnectTime = time.Now()
	glog.Debugf("MQTT Client[%s] connect success", c.Param.ClientID)
	return nil
}

// 检查连接状态
func (c *ReportServiceGW) isConnected() bool {
	if c.Client == nil || c.Status != 1 || !c.Enable {
		return false
	}

	// 只使用端口检测，避免ping消息的问题
	return c.checkPortConnection()
}

// 通过端口检测连接状态（类似telnet）
func (c *ReportServiceGW) checkPortConnection() bool {
	address := fmt.Sprintf("%s:%s", c.IP, c.Port)

	// 尝试建立TCP连接
	conn, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()

	return true
}

// 监控连接状态并自动重连
func (c *ReportServiceGW) monitorConnection() {
	ticker := time.NewTicker(time.Duration(c.Interval) * time.Second) // 使用配置的检查间隔
	defer ticker.Stop()

	for {
		select {
		case <-c.stopChan:
			return
		case <-ticker.C:
			if c.Status == 1 && !c.isConnected() {
				c.reconnect()
			}
		}
	}
}

// 重连逻辑
func (c *ReportServiceGW) reconnect() {
	// 关闭旧连接
	c.closeClient()
	// 等待一段时间后重连
	reconnectDelay := time.Duration(5) * time.Second
	time.Sleep(reconnectDelay)

	err := c.connect()
	if err != nil {
		glog.Errorf("MQTT Client[%s] reconnect failed: %v", c.Param.ClientID, err)
	} else {
	}
}

// 控制类业务逻辑
func f(received paho.PublishReceived) (bool, error) {
	message := string(received.Packet.Payload)
	glog.Debug("mqttReceived topic ", received.Packet.Topic, "data ", message)
	if strings.Contains(received.Packet.Topic, "gwCtl") {
		controlData <- message
	} else if strings.Contains(received.Packet.Topic, "theme/device/control") {
		diracControlTopic = received.Packet.Topic
		diracControlData <- message
	}
	return true, nil
}

func (c *ReportServiceGW) closeClient() {
	if c == nil || c.Client == nil {
		return
	}
	err := c.Client.Close()
	if err != nil {
		glog.Errorf("failed to send Disconnect: %s", err)
		return
	}
	c.Client = nil
	glog.Warningf("close client %v success", c.Param.ClientID)
}

// PublishData 发布
func (c *ReportServiceGW) PublishData(message []byte, respTopic ...string) error {
	err := c.Publish(c.Param.DataTopic, message, respTopic...)
	if err != nil {
		lost_data.DataLost(gctx.New(), c.Param.DataTopic, string(message))
		return err
	}

	return nil
}

func (c *ReportServiceGW) Publish(topic string, buf []byte, respTopic ...string) error {
	if c.Status != 1 {
		return nil
	}
	if c.Client != nil {
		return c.Client.Pub(context.TODO(), topic, buf, respTopic...)
	}

	return fmt.Errorf("MQTT客户端未连接")
}

func (c *ReportServiceGW) ProcessCollEvent(sub eventBus.Sub) {
	defer func() {
		// 清理订阅 - 关闭channel
		close(sub.Out())
	}()

	for {
		select {
		case msg, ok := <-sub.Out():
			if !ok {
				glog.Debugf("MQTT客户端[%s]订阅通道已关闭", c.Param.ClientID)
				return
			}
			{
				subMsg := msg.(device.CollectInterfaceEventTemplate)
				switch subMsg.Topic {
				case "onLine":
					{
						// TODO 时间戳和校验位
						topic := fmt.Sprintf("theme/device/online/%v/req", c.Param.ClientID)
						data := fmt.Sprintf("%v:%v:%v:sc,1:%v:", SttVersion, communication.Project.Projectid,
							subMsg.Channel, gtime.Now().UnixNano())
						messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(data)))[2:10]
						messageStrSrc := data + messageStrMd5
						for _, gw := range ReportServiceGWList {
							if gw.Status == 1 && gw.Enable && gw.Client != nil {
								err := gw.Client.Pub(gctx.New(), topic, []byte(messageStrSrc))
								if err != nil {
									lost_data.DataLost(gctx.New(), topic, messageStrSrc)
								}
							}
						}
					}
				case "offLine":
					{
						c.sendOffLine(subMsg.Channel, subMsg.Time)
					}
				case "updateVariables":
					{
						// 更新设备的通信状态
						updateVariables(c.Id, subMsg.Channel, subMsg.Time, subMsg.Content)
					}
				case "updateStatus":
					updateStatus(subMsg.Channel, subMsg.Content, subMsg.Time)
				}
			}
		case <-c.stopChan:
			glog.Debugf("MQTT客户端[%s]ProcessCollEvent已停止", c.Param.ClientID)
			return
		default:
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func (c *ReportServiceGW) sendOffLine(channel string, t *gtime.Time) {
	topic := fmt.Sprintf("theme/device/offline/%v/req", c.Param.ClientID)
	if t == nil {
		t = gtime.Now()
	}
	data := fmt.Sprintf("%v:%v:%v:sc,0:%v:", SttVersion, communication.Project.Projectid, channel, t.UnixNano())
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(data)))[2:10]
	messageStrSrc := data + messageStrMd5
	for _, gw := range ReportServiceGWList {
		if gw != nil && gw.Status == 1 && gw.Enable && gw.Client != nil {
			err := gw.Client.Pub(gctx.New(), topic, []byte(messageStrSrc))
			if err != nil {
				lost_data.DataLost(gctx.New(), topic, messageStrSrc)
			}
		}
	}
}

func updateStatus(channel string, content interface{}, t *gtime.Time) {
}

// updateVariables 更新上报数据，如果上报不成功，先暂存
func updateVariables(nodeId uint, channel string, date *gtime.Time, content interface{}) {
	field := gconv.Strings(content)
	messageStr := SttVersion + ":" + channel + ":" + strings.Join(field, ";") + ":" + fmt.Sprintf("%v", date.UnixNano()) + ":"

	projectId := communication.Project.Projectid
	if projectId != "" {
		messageStr = SttVersion + ":" + projectId + ":" + channel + ":" + strings.Join(field, ";") + ":" + fmt.Sprintf("%v", date.UnixNano()) + ":"
	}
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5

	var err error
	for _, gw := range ReportServiceGWList {
		err = gw.PublishData([]byte(messageStrSrc))
		if err != nil {
			glog.Error("updateVariables failed", err)
			break
		}
	}
}
