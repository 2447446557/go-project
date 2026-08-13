package pid

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/redis/go-redis/v9"
)

// Service pid 服务。
type Service struct {
	cfg  *Config
	redis *redis.Client
}

// New 创建服务并初始化全局参数。
func New(cfg *Config) *Service {
	InitLimits(cfg)
	svc := &Service{cfg: cfg}
	if cfg.Redis.Default != "" {
		svc.redis = newRedis(cfg.Redis.Default)
	} else {
		svc.redis = newRedis("127.0.0.1:6379")
	}
	return svc
}

// newRedis 解析 "host:port,db" 格式地址。
func newRedis(addr string) *redis.Client {
	host := addr
	db := 0
	if i := strings.LastIndex(addr, ","); i > 0 {
		host = addr[:i]
		fmt.Sscanf(addr[i+1:], "%d", &db)
	}
	return redis.NewClient(&redis.Options{
		Addr: host,
		DB:   db,
	})
}

// Run 启动：ModbusTCP server + PID 服务，阻塞直到 ctx 取消。
func (s *Service) Run(ctx context.Context) error {
	go func() {
		if err := StartMbserver(s.cfg); err != nil {
			logx.S.Errorf("modbus server 退出: %v", err)
		}
	}()

	StartPIDServer(ctx, s.cfg, s.redis)

	logx.S.Infof("pid 服务启动完成: cv=%v sv=%v", s.cfg.PID.CvChannel, s.cfg.PID.SvChannel)
	<-ctx.Done()
	return nil
}

// checkRedis 连通性检查（供测试）。
func (s *Service) checkRedis() error {
	if s.redis == nil {
		return fmt.Errorf("redis 未配置")
	}
	_, err := net.DialTimeout("tcp", s.redis.Options().Addr, 2e9)
	return err
}
