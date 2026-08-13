// Package influxutil Influx 设备在线状态查询工具（原 influxUtil）。
// 定时扫描所有 channel 最新数据判断 online/offline/none，提供 HTTP API。
// 重构：去掉 gf/v2 与 bq-db 私有库依赖，改用标准库 HTTP + influxx。
package influxutil

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/influxx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/viper"
)

// Config 配置（对应旧 config.toml）。
type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Influx  InfluxConfig  `mapstructure:"influxdb"`
	Cron    CronConfig    `mapstructure:"cron"`
	// CSVPath channel 列表路径（相对可执行文件目录，默认 resource/channel.csv）
	CSVPath string `mapstructure:"csvPath"`
}

// ServerConfig 对应 [server] 段。
type ServerConfig struct {
	Address string `mapstructure:"address"`
}

// InfluxConfig 对应 [influxdb] 段。
type InfluxConfig struct {
	Default InfluxInstance `mapstructure:"default"`
}

// InfluxInstance 单个实例。
type InfluxInstance struct {
	Link   string `mapstructure:"link"`
	Dbname string `mapstructure:"dbname"`
}

// CronConfig 对应 [cron] 段。
type CronConfig struct {
	Express string `mapstructure:"express"`
}

// LoadConfig 从 viper 加载配置。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	if cfg.Server.Address == "" {
		cfg.Server.Address = ":8000"
	}
	if cfg.Cron.Express == "" {
		cfg.Cron.Express = "*/5 * * * * *"
	}
	return cfg, nil
}

// ChannelId channel 状态。
type ChannelId struct {
	Channel  string `json:"channel"`
	Location string `json:"location"`
	Gateway  string `json:"gateway"`
	Time     string `json:"time"`
	Status   string `json:"status"`
}

// Service influxutil 服务。
type Service struct {
	cfg         *Config
	flux        *influxx.Client
	channels    []*ChannelId
	gatewayList []string
	cache       sync.Map // channel → *ChannelId 状态缓存
}

// New 创建服务。
func New(cfg *Config) *Service {
	return &Service{cfg: cfg}
}

// Run 启动：加载 channel 列表 → 定时扫描 → HTTP API，阻塞直到 ctx 取消。
func (s *Service) Run(ctx context.Context) error {
	if err := s.loadChannels(); err != nil {
		return err
	}
	if s.cfg.Influx.Default.Link == "" {
		return fmt.Errorf("influxdb.default.link 未配置")
	}
	s.flux = influxx.New(ctx, influxx.Config{
		Enable:   true,
		Addr:     s.cfg.Influx.Default.Link,
		Database: s.cfg.Influx.Default.Dbname,
		Timeout:  10 * time.Second,
	})
	defer s.flux.Close()

	// 立即扫描一轮
	s.Do(ctx)
	// 定时扫描
	interval := cronToInterval(s.cfg.Cron.Express)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.Do(ctx)
			}
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/influx/status/real-time", s.handleRealTimeStatus)
	mux.HandleFunc("/influx/gateway", s.handleGatewayList)
	mux.HandleFunc("/influx/status/refresh", s.handleRefresh)
	mux.HandleFunc("/influx/insert", s.handleInsert)
	mux.HandleFunc("/influx/get", s.handleGet)

	server := &http.Server{Addr: s.cfg.Server.Address, Handler: mux}
	logx.S.Infof("influxutil HTTP 服务启动: %s", s.cfg.Server.Address)
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	if err := server.ListenAndServe(); err != nil && ctx.Err() == nil {
		return err
	}
	return nil
}

// loadChannels 从 CSV 加载 channel 列表（channel, location, gateway）。
func (s *Service) loadChannels() error {
	path := s.cfg.CSVPath
	if path == "" {
		dir, err := executableDir()
		if err != nil {
			return err
		}
		path = filepath.Join(dir, "resource", "channel.csv")
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开 channel.csv 失败: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	data, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("解析 channel.csv 失败: %w", err)
	}

	res := make([]*ChannelId, 0, len(data))
	gatewaySet := map[string]struct{}{}
	for _, row := range data {
		if len(row) < 3 {
			continue
		}
		if _, ok := gatewaySet[row[2]]; !ok {
			gatewaySet[row[2]] = struct{}{}
			s.gatewayList = append(s.gatewayList, row[2])
		}
		res = append(res, &ChannelId{
			Channel:  row[0],
			Location: row[1],
			Gateway:  row[2],
		})
	}
	s.channels = res
	logx.S.Infof("加载 channel %d 个", len(res))
	return nil
}

// Do 扫描所有 channel 状态。
func (s *Service) Do(ctx context.Context) {
	var wg sync.WaitGroup
	for _, ch := range s.channels {
		wg.Add(1)
		go func(ch *ChannelId) {
			defer wg.Done()
			s.updateStatus(ctx, ch)
		}(ch)
		wg.Wait()
	}
}

// updateStatus 查询 channel 最新数据判断在线状态。
func (s *Service) updateStatus(ctx context.Context, channel *ChannelId) {
	if !s.flux.ClientIsExit() {
		return
	}
	q := fmt.Sprintf(`SELECT * FROM "%v" ORDER BY time DESC limit 1 TZ('Asia/Shanghai')`, channel.Channel)
	response, err := s.flux.QueryString(q)
	if err != nil {
		logx.S.Errorf("iflux err: %v", err)
		return
	}
	rows := parseSeries(response)
	if len(rows) == 0 {
		channel.Status = "none"
		channel.Time = time.Now().Format("2006-01-02 15:04:05")
		s.cache.Store(channel.Channel, cloneChannel(channel))
		return
	}
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		t, ok := parseTimeValue(row["time"])
		if !ok {
			continue
		}
		if time.Now().Add(-2 * time.Hour).Before(t) {
			channel.Status = "online"
		} else {
			channel.Status = "offline"
		}
		channel.Time = t.Format("2006-01-02 15:04:05")
		s.cache.Store(channel.Channel, cloneChannel(channel))
	}
}

// handleRealTimeStatus GET /influx/status/real-time?gateway=xxx
func (s *Service) handleRealTimeStatus(w http.ResponseWriter, r *http.Request) {
	gatewayFilter := map[string]struct{}{}
	for _, g := range strings.Split(r.URL.Query().Get("gateway"), ",") {
		if g != "" {
			gatewayFilter[g] = struct{}{}
		}
	}
	res := map[string][]*ChannelId{"none": {}, "online": {}, "offline": {}}
	for _, id := range s.channels {
		if len(gatewayFilter) > 0 {
			if _, ok := gatewayFilter[id.Gateway]; !ok {
				continue
			}
		}
		if v, ok := s.cache.Load(id.Channel); ok {
			data := v.(*ChannelId)
			res[data.Status] = append(res[data.Status], data)
		}
	}
	writeJSON(w, res)
}

// handleGatewayList GET /influx/gateway
func (s *Service) handleGatewayList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]interface{}{"gateway": s.gatewayList})
}

// handleRefresh POST /influx/status/refresh
func (s *Service) handleRefresh(w http.ResponseWriter, r *http.Request) {
	s.Do(r.Context())
	writeJSON(w, map[string]interface{}{"code": 200})
}

// handleInsert POST /influx/insert
func (s *Service) handleInsert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channel string                 `json:"channel"`
		Time    string                 `json:"time"`
		Param   map[string]interface{} `json:"param"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]interface{}{"code": -1})
		return
	}
	if req.Channel == "" || req.Param == nil {
		writeJSON(w, map[string]interface{}{"code": -1})
		return
	}
	t := time.Now()
	if req.Time != "" {
		if parsed, err := time.Parse("2006-01-02 15:04:05", req.Time); err == nil {
			t = parsed
		}
	}
	req.Param["time"] = t
	if err := s.insert(r.Context(), req.Channel, req.Param); err != nil {
		logx.S.Errorf("iflux: %v", err)
		writeJSON(w, map[string]interface{}{"code": -1})
		return
	}
	writeJSON(w, map[string]interface{}{"code": 200})
}

// handleGet GET /influx/get
func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]interface{}{"code": 200})
}

// insert 写入数据点。
func (s *Service) insert(ctx context.Context, channel string, param map[string]interface{}) error {
	if !s.flux.ClientIsExit() {
		return fmt.Errorf("influx 未连接")
	}
	t, ok := param["time"].(time.Time)
	if !ok {
		t = time.Now()
	}
	pt, err := newPoint(channel, param, t)
	if err != nil {
		return err
	}
	return s.flux.WritePoint(pt, s.cfg.Influx.Default.Dbname)
}

func cloneChannel(c *ChannelId) *ChannelId {
	cp := *c
	return &cp
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// cronToInterval 简单解析 cron 表达式（*/N 秒/分），回退 5 分钟。
func cronToInterval(express string) time.Duration {
	parts := strings.Fields(express)
	if len(parts) > 0 && strings.HasPrefix(parts[0], "*/") {
		var n int
		if _, err := fmt.Sscanf(parts[0], "*/%d", &n); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 5 * time.Minute
}

func executableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}
