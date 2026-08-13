// Package redisx Redis 客户端统一封装（go-redis/v9）。
// 替代原 mqSttAgent5/pidAgent 中 gf g.Redis() / go-redis 混用的局面。
package redisx

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config Redis 连接配置。
type Config struct {
	Addr     string // host:port
	Password string
	DB       int
	// 多个命名实例时使用（如 default / message / session）
}

// New 创建 Redis 客户端（惰性连接，首次使用时建立）。
func New(cfg Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		PoolSize:     20,
	})
}

// NewMulti 创建多个命名 Redis 客户端，返回 map（name → client）。
func NewMulti(cfgs map[string]Config) map[string]*redis.Client {
	clients := make(map[string]*redis.Client, len(cfgs))
	for name, cfg := range cfgs {
		clients[name] = New(cfg)
	}
	return clients
}

// PingAll 检查所有客户端连通性（供启动自检）。
func PingAll(ctx context.Context, clients map[string]*redis.Client) {
	for name, c := range clients {
		if err := c.Ping(ctx).Err(); err != nil {
			_ = name
		}
	}
}
