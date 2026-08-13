// Package nb NB 电表守护（原 nbAgent）。
// TCP 监听 NB 电表心跳与数据上报，Checkin 平台获取指令并执行，
// 结果回传平台 / NSQ。当前启用 nbe0923 协议（单相/三相 DLT645 帧）。
package nb

import (
	"context"
	"fmt"

	"github.com/baiqingenergy/guards/internal/app/nb/nbe0923"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/viper"
)

// Config 配置（对应旧 config.toml 的 servers / urls / nsq 段）。
type Config struct {
	Servers []string `mapstructure:"servers"`
	Urls    []string `mapstructure:"urls"`
	// LiveCheckTimeoutSeconds 心跳超时检查（默认 3600）
	LiveCheckTimeoutSeconds int64 `mapstructure:"nbe_liveCheckTimeoutSeconds"`
	NSQ                     NSQConfig `mapstructure:"nsq"`
	// DingToken 钉钉机器人 token（原硬编码，改为配置）
	DingToken string `mapstructure:"dingdingToken"`
}

// NSQConfig 对应 [nsq] 段。
type NSQConfig struct {
	Addr         string `mapstructure:"addr"`
	Topic        string `mapstructure:"topic"`
	SaveProd     bool   `mapstructure:"saveProd"`
	SaveProject  bool   `mapstructure:"saveProject"`
	SaveTest     bool   `mapstructure:"saveTest"`
	TestTopic    string `mapstructure:"testTopic"`
}

// LoadConfig 从 viper 加载配置。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	if cfg.LiveCheckTimeoutSeconds == 0 {
		cfg.LiveCheckTimeoutSeconds = 3600
	}
	return cfg, nil
}

// Service nb 服务。
type Service struct {
	cfg *Config
}

// New 创建服务。
func New(cfg *Config) *Service {
	return &Service{cfg: cfg}
}

// Run 启动全部 nbe0923 守护服务，阻塞直到 ctx 取消。
func (s *Service) Run(ctx context.Context) error {
	if len(s.cfg.Servers) < 1 {
		return fmt.Errorf("servers.nbe 未配置")
	}
	if len(s.cfg.Servers) != len(s.cfg.Urls) {
		return fmt.Errorf("servers.nbe 与 urls.nbe 数量不匹配")
	}

	// 注入全局配置（替代原 gcfg 全局读取）
	nbe0923.DingToken = s.cfg.DingToken
	nbe0923.NSQAddr = s.cfg.NSQ.Addr
	nbe0923.NSQTopic = s.cfg.NSQ.Topic
	nbe0923.NSQSaveProd = s.cfg.NSQ.SaveProd
	nbe0923.NSQSaveProject = s.cfg.NSQ.SaveProject
	nbe0923.NSQTestTopic = s.cfg.NSQ.TestTopic
	nbe0923.NSQSaveTest = s.cfg.NSQ.SaveTest

	for k, srv := range s.cfg.Servers {
		addr := srv
		checkinUrl := s.cfg.Urls[k]
		go nbe0923.Nbe0923GuardServer(addr, checkinUrl, s.cfg.LiveCheckTimeoutSeconds)
		logx.S.Infof("nb 守护服务启动: %v → %v", addr, checkinUrl)
	}

	<-ctx.Done()
	return nil
}
