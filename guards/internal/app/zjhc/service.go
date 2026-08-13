// Package zjhc 浙江弘倡三相表采集（原 zjhcAgent）。
// TCP 监听表计主动连接：心跳建链、定时下发查询帧、
// 解析 BCD 响应，集齐电能后组 bq00,stt 报文上报 realTimeData。
package zjhc

import (
	"context"
	"crypto/md5"
	"encoding/csv"
	"fmt"
	"io"
	"net"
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

// DefaultChannel 未配置 channel 时的默认通道名。
const DefaultChannel = "zjhc_elect"

// Config 配置（对应旧 config.yaml 的 socket / mqtt 段）。
type Config struct {
	Socket SocketConfig `mapstructure:"socket"`
	MQTT   MQTTConfig   `mapstructure:"mqtt"`
	// CSVPath 通道映射表路径（相对可执行文件目录）
	CSVPath string `mapstructure:"csvPath"`
}

// SocketConfig 对应 [socket] 段。
type SocketConfig struct {
	Port string `mapstructure:"port"`
	Cron string `mapstructure:"cron"`
}

// MQTTConfig 对应 [mqtt] 段。
type MQTTConfig struct {
	Enable   bool     `mapstructure:"enable"`
	Broker   string   `mapstructure:"broker"`
	ClientID string   `mapstructure:"clientID"`
	Flag     string   `mapstructure:"flag"`
	SubTopic []string `mapstructure:"subscription"`
}

// LoadConfig 从 viper 加载配置。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	if cfg.Socket.Port == "" {
		cfg.Socket.Port = ":8826"
	}
	return cfg, nil
}

// ElectValue 单次采集值。
type ElectValue struct {
	Value          interface{}
	LastUpdateTime time.Time
}

// ElectValueTemplate 字段模板。
type ElectValueTemplate struct {
	Name  string        `json:"name"`
	Type  string        `json:"type"`
	Value []*ElectValue `json:"value"`
}

// ElectUpload 表计设备状态。
type ElectUpload struct {
	Value   map[string]*ElectValueTemplate `json:"value"`
	Time    time.Time                      `json:"time"`
	Address string                         `json:"-"`
	Channel string                         `json:"-"`
}

// Service zjhc 服务。
type Service struct {
	cfg        *Config
	devices    map[string]*ElectUpload // address → 设备
	devicesMu  sync.Mutex
	chanMap    map[string]string // address → channel
	mqttCli    mqtt.Client
	cronTimers map[string]*time.Ticker // address → 定时查询
}

// LoadChannelMap 加载通道映射 CSV（address → channel）。
func (s *Service) LoadChannelMap() error {
	path := s.cfg.CSVPath
	if path == "" {
		dir, err := executableDir()
		if err != nil {
			return err
		}
		path = filepath.Join(dir, "resource", "山东柏清-浙江弘倡三相电表.csv")
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开通道映射表失败: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	data, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("解析通道映射表失败: %w", err)
	}
	for _, row := range data {
		if len(row) >= 3 {
			s.chanMap[row[0]] = row[2]
		}
	}
	logx.S.Infof("加载通道映射 %d 条", len(s.chanMap))
	return nil
}

// Run 启动：连接 MQTT → TCP 监听 → 阻塞直到 ctx 取消。
func (s *Service) Run(ctx context.Context) error {
	if err := s.connect(ctx); err != nil {
		return err
	}
	defer s.mqttCli.Disconnect(100)

	ln, err := net.Listen("tcp", s.cfg.Socket.Port)
	if err != nil {
		return fmt.Errorf("监听 %s 失败: %w", s.cfg.Socket.Port, err)
	}
	defer ln.Close()
	logx.S.Infof("zjhc TCP 监听 %s", s.cfg.Socket.Port)

	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			logx.S.Errorf("accept 失败: %v", err)
			continue
		}
		go s.receive(ctx, conn)
	}
}

// connect 连接 MQTT。
func (s *Service) connect(ctx context.Context) error {
	if !s.cfg.MQTT.Enable {
		return fmt.Errorf("mqtt 未启用")
	}
	opts := mqtt.NewClientOptions().
		AddBroker(s.cfg.MQTT.Broker).
		SetClientID(s.cfg.MQTT.ClientID).
		SetKeepAlive(60 * time.Second).
		SetAutoReconnect(true)
	cli := mqtt.NewClient(opts)
	if token := cli.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("mqtt 连接失败: %w", token.Error())
	}
	s.mqttCli = cli
	return nil
}

// receive 单连接收发循环。
func (s *Service) receive(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				logx.S.Errorf("tcp receive: %v", err)
			}
			return
		}
		if n > 0 {
			s.process(conn, buf[:n])
		}
	}
}

// process 按帧长分发：81 注册包忽略 / 6 心跳包建链 / 其他为采集数据。
func (s *Service) process(conn net.Conn, data []byte) {
	switch len(data) {
	case 81:
		// 注册包，原实现忽略
	case 6:
		s.heart(conn, data)
	default:
		address, finish := s.parseCustomUpload(data)
		if finish {
			s.report(address)
		}
	}
}

// heartAddress 从心跳帧提取设备地址（6 字节反序地址）。
func (s *Service) heartAddress(data []byte) string {
	return electx.GetAddress(electx.GetHexString(data))
}

// heart 心跳：未注册设备则初始化并开始定时查询。
func (s *Service) heart(conn net.Conn, data []byte) {
	address := s.heartAddress(data)
	s.devicesMu.Lock()
	p := s.devices[address]
	if p == nil {
		p = &ElectUpload{
			Channel: s.chanMap[address],
			Value:   newElectValueTemplate(),
			Address: address,
		}
		s.devices[address] = p
		s.startQuery(conn, address)
	}
	s.devicesMu.Unlock()
	logx.S.Debugf("心跳地址 %v", address)
}

// startQuery 立即查询一次并启动定时查询。
func (s *Service) startQuery(conn net.Conn, address string) {
	s.doQuery(conn, address)
	if s.cfg.Socket.Cron == "" {
		return
	}
	if _, ok := s.cronTimers[address]; ok {
		return
	}
	// cron 为 "0 */1 * * * *" 格式（秒 分 时 日 月 周），取间隔分钟数简化为每 N 分钟轮询
	interval := cronToInterval(s.cfg.Socket.Cron)
	ticker := time.NewTicker(interval)
	s.cronTimers[address] = ticker
	go func(addr string) {
		for range ticker.C {
			s.devicesMu.Lock()
			p := s.devices[addr]
			s.devicesMu.Unlock()
			if p == nil || p.Address == "" {
				return
			}
			s.doQuery(conn, addr)
		}
	}(address)
}

// doQuery 下发五项抄表指令。
func (s *Service) doQuery(conn net.Conn, address string) {
	addrBytes := electx.GetByte(strings.Join(electx.ParseReverseData(address), ""))
	for _, frame := range electx.QueryFrames(addrBytes) {
		if _, err := conn.Write(frame); err != nil {
			logx.S.Errorf("查询帧写入失败: %v", err)
			return
		}
		time.Sleep(3 * time.Second)
	}
}

// parseCustomUpload 解析表计主动上传的数据包。
func (s *Service) parseCustomUpload(data []byte) (string, bool) {
	if len(data) < 14 {
		return "", false
	}
	address, res, final := electx.ParseElectFrame(data)
	if address == "" {
		return "", false
	}
	s.update(address, res)
	return address, final
}

// update 更新设备字段缓存。
func (s *Service) update(address string, data map[string]interface{}) {
	s.devicesMu.Lock()
	p := s.devices[address]
	if p == nil {
		s.devicesMu.Unlock()
		logx.S.Warnf("未找到设备 %v", address)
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
	s.devicesMu.Unlock()
}

// report 组包上报。
func (s *Service) report(address string) {
	s.devicesMu.Lock()
	p := s.devices[address]
	if p == nil {
		s.devicesMu.Unlock()
		return
	}
	items, lastUpdate, ok := s.latestData(p)
	p.Time = time.Now()
	s.devicesMu.Unlock()

	if !ok {
		logx.S.Warnf("设备 %v 字段不齐，跳过上报", address)
		return
	}
	channel := fmt.Sprintf("%v_%v", DefaultChannel, p.Address)
	if len(p.Channel) > 0 {
		channel = p.Channel
	}
	messageStr := "bq00,stt" + ":" + channel + ":" + strings.Join(items, ";") + ":" + fmt.Sprintf("%v", lastUpdate.UnixNano()) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	msg := []byte(messageStr + messageStrMd5)

	if token := s.mqttCli.Publish("realTimeData", 1, false, msg); token.Wait() && token.Error() != nil {
		logx.S.Errorf("上报失败: %v", token.Error())
	}
}

// latestData 取最新值列表；字段不齐返回 false（与原实现一致）。
func (s *Service) latestData(p *ElectUpload) ([]string, time.Time, bool) {
	var (
		lastUpdate time.Time
		col        = len(p.Value)
		items      []string
	)
	for _, tpl := range p.Value {
		if len(tpl.Value) == 0 {
			logx.S.Errorf("[zjhcAgent] elect lack parts fields %v", tpl.Type)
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

// newElectValueTemplate 标准电表字段模板（ep/ua/ub/uc/ia/ib/ic/p/pf）。
func newElectValueTemplate() map[string]*ElectValueTemplate {
	return map[string]*ElectValueTemplate{
		"ep": {Name: "正有功电能", Type: "ep", Value: make([]*ElectValue, 0)},
		"ua": {Name: "A相电压", Type: "ua", Value: make([]*ElectValue, 0)},
		"ub": {Name: "B相电压", Type: "ub", Value: make([]*ElectValue, 0)},
		"uc": {Name: "C相电压", Type: "uc", Value: make([]*ElectValue, 0)},
		"ia": {Name: "A相电流", Type: "ia", Value: make([]*ElectValue, 0)},
		"ib": {Name: "B相电流", Type: "ib", Value: make([]*ElectValue, 0)},
		"ic": {Name: "C相电流", Type: "ic", Value: make([]*ElectValue, 0)},
		"p":  {Name: "功率", Type: "p", Value: make([]*ElectValue, 0)},
		"pf": {Name: "功率因数", Type: "pf", Value: make([]*ElectValue, 0)},
	}
}

// cronToInterval 把旧格式 cron（"0 */1 * * * *" 秒分时日月周）转为轮询间隔。
// 仅支持 "*/N" 分钟级表达，其余回退 1 分钟。
func cronToInterval(cron string) time.Duration {
	parts := strings.Fields(cron)
	if len(parts) >= 2 && strings.HasPrefix(parts[1], "*/") {
		var n int
		if _, err := fmt.Sscanf(parts[1], "*/%d", &n); err == nil && n > 0 {
			return time.Duration(n) * time.Minute
		}
	}
	return time.Minute
}

func executableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}

// New 创建 zjhc 服务。
func New(cfg *Config) *Service {
	return &Service{
		cfg:        cfg,
		devices:    make(map[string]*ElectUpload),
		chanMap:    make(map[string]string),
		cronTimers: make(map[string]*time.Ticker),
	}
}
