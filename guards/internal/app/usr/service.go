// Package usr 有人串口电表采集（原 usrAgent）。
// 经有人（USR）串口服务器 MQTT 数据透传，定时下发抄表帧、
// 解析 BCD 响应，集齐电能后组 bq00,stt 报文上报 realTimeData。
package usr

import (
	"context"
	"crypto/md5"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/electx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/viper"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	DefaultInterval = 10
	DefaultDataCSV  = "resource/data.csv"
)

// Config 配置（对应旧 config.toml 的 mqtt / interval / mqtt.send 段）。
type Config struct {
	MQTT     MQTTConfig `mapstructure:"mqtt"`
	Interval int        `mapstructure:"interval"`
	// DataTopic 抄表帧发送主题（旧配置 mqtt.send）
	DataTopic string `mapstructure:"-"`
	// CSVPath 设备表路径（相对可执行文件目录）
	CSVPath string `mapstructure:"csvPath"`
}

// MQTTConfig 对应 [mqtt] 段。
type MQTTConfig struct {
	Enable       bool     `mapstructure:"enable"`
	Broker       string   `mapstructure:"broker"`
	ClientID     string   `mapstructure:"clientID"`
	Flag         string   `mapstructure:"flag"`
	Subscription []string `mapstructure:"subscription"`
}

// LoadConfig 从 viper 加载配置。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{
		Interval: DefaultInterval,
	}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	cfg.DataTopic = v.GetString("mqtt.send")
	if cfg.DataTopic == "" {
		cfg.DataTopic = "usr/wego/send"
	}
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultInterval
	}
	return cfg, nil
}

// ElectValue 单次采集值。
type ElectValue struct {
	Value          interface{}
	LastUpdateTime time.Time
}

// ElectValueTemplate 字段模板（名称 + 类型 + 值历史）。
type ElectValueTemplate struct {
	Name  string        `json:"name"`
	Type  string        `json:"type"`
	Value []*ElectValue `json:"value"`
}

// Equipment 电表设备（来自设备表 CSV）。
type Equipment struct {
	ChannelId string // channel_id
	Location  string // 安装位置
	UsrFlag   string // 有人服务标识
	Address   string // 电表地址
	Value     map[string]*ElectValueTemplate
	Time      time.Time
}

// Service usr 服务。
type Service struct {
	cfg      *Config
	eqList   []*Equipment
	eqMu     sync.Mutex
	mqttCli  mqtt.Client
	response chan *Response // 有人云透传回来的报文
}

// Response 有人云 MQTT 响应。
type Response struct {
	Topic   string
	Payload []byte
}

// LoadEquipment 从 CSV 加载设备表。
func (s *Service) LoadEquipment() error {
	path := s.cfg.CSVPath
	if path == "" {
		dir, err := executableDir()
		if err != nil {
			return err
		}
		path = filepath.Join(dir, DefaultDataCSV)
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开设备表 %s 失败: %w", path, err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	data, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("解析设备表失败: %w", err)
	}
	if len(data) < 1 {
		return nil
	}

	eq := make([]*Equipment, 0, len(data)-1)
	for i, row := range data {
		if i == 0 || len(row) < 3 {
			continue
		}
		eq = append(eq, &Equipment{
			ChannelId: row[0],
			Location:  row[1],
			UsrFlag:   row[2],
			Value:     newValueTemplate(),
		})
	}
	s.eqMu.Lock()
	s.eqList = eq
	s.eqMu.Unlock()
	logx.S.Infof("加载设备 %d 台", len(eq))
	return nil
}

// newValueTemplate 电表字段模板（与 zjhc 同源：ua/ub/uc/ia/ib/ic/p/pf/ep）。
// 注：原 usrAgent 的 Equipment.Value 从未初始化（nil map），update 永不写入、
// 永不齐备上报；此处修复并与 zjhc 行为对齐。
func newValueTemplate() map[string]*ElectValueTemplate {
	return map[string]*ElectValueTemplate{
		"ep": {Type: "ep", Value: make([]*ElectValue, 0)},
		"ua": {Type: "ua", Value: make([]*ElectValue, 0)},
		"ub": {Type: "ub", Value: make([]*ElectValue, 0)},
		"uc": {Type: "uc", Value: make([]*ElectValue, 0)},
		"ia": {Type: "ia", Value: make([]*ElectValue, 0)},
		"ib": {Type: "ib", Value: make([]*ElectValue, 0)},
		"ic": {Type: "ic", Value: make([]*ElectValue, 0)},
		"p":  {Type: "p", Value: make([]*ElectValue, 0)},
		"pf": {Type: "pf", Value: make([]*ElectValue, 0)},
	}
}

// Run 启动：连接 MQTT → 采集循环 → 解析循环 → 上报，阻塞直到 ctx 取消。
func (s *Service) Run(ctx context.Context) error {
	if err := s.connect(ctx); err != nil {
		return err
	}
	defer s.mqttCli.Disconnect(100)

	go s.responseLoop(ctx)
	// 定时轮询所有设备
	interval := time.Duration(s.cfg.Interval) * time.Second
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.pollAll(ctx)
			}
		}
	}()
	// 启动立即轮询一轮
	s.pollAll(ctx)

	logx.S.Infof("usr 启动完成，订阅主题: %v，采集间隔: %v", s.cfg.MQTT.Subscription, interval)
	<-ctx.Done()
	return nil
}

// connect 连接有人云 MQTT 并订阅透传主题。
func (s *Service) connect(ctx context.Context) error {
	if !s.cfg.MQTT.Enable {
		return fmt.Errorf("mqtt 未启用")
	}
	opts := mqtt.NewClientOptions().
		AddBroker(s.cfg.MQTT.Broker).
		SetClientID(s.cfg.MQTT.ClientID).
		SetKeepAlive(60 * time.Second).
		SetAutoReconnect(true)
	opts.SetOnConnectHandler(func(c mqtt.Client) {
		for _, topic := range s.cfg.MQTT.Subscription {
			if token := c.Subscribe(topic, 1, s.onMessage); token.Wait() && token.Error() != nil {
				logx.S.Errorf("订阅 %s 失败: %v", topic, token.Error())
			}
		}
		logx.S.Infof("mqtt 已连接，订阅: %v", s.cfg.MQTT.Subscription)
	})
	cli := mqtt.NewClient(opts)
	if token := cli.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("mqtt 连接失败: %w", token.Error())
	}
	s.mqttCli = cli
	return nil
}

func (s *Service) onMessage(_ mqtt.Client, msg mqtt.Message) {
	select {
	case s.response <- &Response{Topic: msg.Topic(), Payload: msg.Payload()}:
	default:
		logx.S.Warnf("响应队列已满，丢弃 %s", msg.Topic())
	}
}

// pollAll 对每台设备下发全部抄表指令。
func (s *Service) pollAll(ctx context.Context) {
	s.eqMu.Lock()
	list := make([]*Equipment, len(s.eqList))
	copy(list, s.eqList)
	s.eqMu.Unlock()

	for _, e := range list {
		// 有人透传：地址段用 0xAA 占位
		for _, frame := range electx.QueryFrames([]byte{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}) {
			topic := fmt.Sprintf("%v/%v", s.cfg.DataTopic, e.UsrFlag)
			if token := s.mqttCli.Publish(topic, 1, false, frame); token.Wait() && token.Error() != nil {
				logx.S.Errorf("mqtt 发送 %v 失败: %v", topic, token.Error())
			}
			time.Sleep(1 * time.Second)
		}
	}
}

// responseLoop 解析有人云回包，集齐电能后上报。
func (s *Service) responseLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case resp := <-s.response:
			usrFlag := ""
			parts := strings.Split(resp.Topic, "/")
			if len(parts) > 0 {
				usrFlag = parts[len(parts)-1]
			}
			_, ok := s.parse(usrFlag, resp.Payload)
			if ok {
				s.report(usrFlag)
			}
		}
	}
}

// parse 解析一帧响应并更新设备缓存。
// 返回 (地址, 是否集齐电能)。
func (s *Service) parse(usrFlag string, data []byte) (string, bool) {
	data = electx.FilterFE(data)
	address, res, final := electx.ParseElectFrame(data)
	if address == "" {
		return "", false
	}
	s.update(usrFlag, res)
	return address, final
}

// update 将解析结果写入设备缓存。
func (s *Service) update(usrFlag string, data map[string]interface{}) {
	s.eqMu.Lock()
	defer s.eqMu.Unlock()

	var p *Equipment
	for _, e := range s.eqList {
		if e.UsrFlag == usrFlag {
			p = e
			break
		}
	}
	if p == nil {
		logx.S.Warnf("未找到设备: %v", usrFlag)
		return
	}
	for k, v := range data {
		if tpl, ok := p.Value[k]; ok {
			tpl.Value = append(tpl.Value, &ElectValue{
				Value:          v,
				LastUpdateTime: time.Now(),
			})
			if len(tpl.Value) > 10 {
				tpl.Value = tpl.Value[10:]
			}
		}
	}
}

// report 组包上报（bq00,stt）。与原实现一致：全部字段齐备（含 ep 附加 value）才上报。
func (s *Service) report(usrFlag string) {
	s.eqMu.Lock()
	var p *Equipment
	for _, e := range s.eqList {
		if e.UsrFlag == usrFlag {
			p = e
			break
		}
	}
	if p == nil {
		s.eqMu.Unlock()
		return
	}
	items, lastUpdate, ok := s.latestData(p)
	p.Time = time.Now()
	s.eqMu.Unlock()

	if !ok {
		logx.S.Warnf("设备 %v 字段不齐，跳过上报", usrFlag)
		return
	}
	messageStr := "bq00,stt" + ":" + p.ChannelId + ":" + strings.Join(items, ";") + ":" + fmt.Sprintf("%v", lastUpdate.UnixNano()) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	msg := []byte(messageStr + messageStrMd5)

	if token := s.mqttCli.Publish("realTimeData", 1, false, msg); token.Wait() && token.Error() != nil {
		logx.S.Errorf("上报失败: %v", token.Error())
	}
}

// latestData 取设备最新值列表；任一字段缺值或 ep 缺失时返回不齐。
// 返回 (字段串列表, 最新时间, 是否齐备)。
func (s *Service) latestData(p *Equipment) ([]string, time.Time, bool) {
	var (
		lastUpdate time.Time
		col        = len(p.Value)
		items      []string
	)
	for _, tpl := range p.Value {
		if len(tpl.Value) == 0 {
			logx.S.Errorf("[usr] elect lack parts fields %v", tpl.Type)
			continue
		}
		latest := tpl.Value[len(tpl.Value)-1]
		items = append(items, fmt.Sprintf("%v,%v", tpl.Type, latest.Value))

		if lastUpdate.IsZero() || latest.LastUpdateTime.After(lastUpdate) {
			lastUpdate = latest.LastUpdateTime
		}
		if tpl.Type == "ep" {
			items = append(items, fmt.Sprintf("%v,%v", "value", latest.Value))
		}
	}
	if len(items) != col+1 || lastUpdate.IsZero() {
		return nil, time.Time{}, false
	}
	return items, lastUpdate, true
}

// MarshalJSON 便于调试输出。
func (s *Service) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"interval": s.cfg.Interval,
		"topic":    s.cfg.DataTopic,
		"devices":  len(s.eqList),
	})
}

func executableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}

// New 创建 usr 服务。
func New(cfg *Config) *Service {
	return &Service{
		cfg:      cfg,
		eqList:   make([]*Equipment, 0),
		response: make(chan *Response, 256),
	}
}
