// Package influxx3 InfluxDB 3.x 客户端（长连接 + 健康检查 + 自动重连）。
// 从 mqSttAgent5/tools/flux/v3 迁移，去 gf 依赖。
package influxx3

import (
	"context"
	"sync"
	"time"

	"github.com/InfluxCommunity/influxdb3-go/v2/influxdb3"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
)

// Config InfluxDB 3.x 连接配置。
type Config struct {
	Enable   bool
	Host     string
	Token    string
	Database string
}

// Client InfluxDB 3.x 长连接客户端。
type Client struct {
	config *Config
	cli    *influxdb3.Client
	mu     sync.RWMutex
	stopCh chan struct{}
	reconCh chan struct{}
}

// New 创建并建立连接；失败时后台重试。
func New(ctx context.Context, cfg Config) *Client {
	c := &Client{
		config:  &cfg,
		stopCh:  make(chan struct{}),
		reconCh: make(chan struct{}, 1),
	}
	if !cfg.Enable {
		return c
	}

	if err := c.connect(ctx); err != nil {
		logx.S.Warnf("influxdb3 初始连接失败: %v", err)
		c.tryReconnect(ctx)
	}
	go c.healthCheckLoop(ctx)
	return c
}

func (c *Client) connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cli != nil {
		c.cli.Close()
	}

	client, err := influxdb3.New(influxdb3.ClientConfig{
		Host:     c.config.Host,
		Token:    c.config.Token,
		Database: c.config.Database,
	})
	if err != nil {
		return err
	}
	c.cli = client
	logx.S.Infof("influxdb3 客户端连接成功")
	return nil
}

func (c *Client) healthCheckLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			c.mu.RLock()
			client := c.cli
			c.mu.RUnlock()
			if client == nil {
				c.tryReconnect(ctx)
			}
		case <-c.reconCh:
			c.tryReconnect(ctx)
		}
	}
}

func (c *Client) tryReconnect(ctx context.Context) {
	const maxRetries = 3
	for i := 0; i < maxRetries; i++ {
		time.Sleep(time.Duration(i+1) * time.Second)
		if err := c.connect(ctx); err == nil {
			logx.S.Infof("influxdb3 重连成功")
			return
		}
	}
	logx.S.Warnf("influxdb3 多次重连失败")
}

// WritePoints 批量写入；db 可选（按项目数据库覆盖）。
func (c *Client) WritePoints(ctx context.Context, points []*influxdb3.Point, db ...string) error {
	if !c.config.Enable || c.cli == nil {
		return nil
	}
	c.mu.RLock()
	client := c.cli
	c.mu.RUnlock()
	if client == nil {
		return nil
	}

	var err error
	if len(db) == 0 {
		err = client.WritePoints(ctx, points)
	} else {
		err = client.WritePoints(ctx, points, influxdb3.WithDatabase(db[0]))
	}
	if err != nil {
		// 写入失败触发重连
		select {
		case c.reconCh <- struct{}{}:
		default:
		}
		return err
	}
	return nil
}

// ClientIsExit 连接是否可用。
func (c *Client) ClientIsExit() bool {
	if !c.config.Enable {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cli != nil
}

// Close 关闭连接。
func (c *Client) Close() {
	select {
	case <-c.stopCh:
		return
	default:
		close(c.stopCh)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cli != nil {
		c.cli.Close()
		c.cli = nil
	}
}
