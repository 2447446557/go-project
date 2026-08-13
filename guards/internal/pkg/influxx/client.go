// Package influxx InfluxDB 1.x 客户端（长连接 + 健康检查 + 自动重连）。
// 从 mqSttAgent5/tools/flux、clearFluxAgent/flux 等多份重复实现中收敛而来。
package influxx

import (
	"context"
	"sync"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	influx "github.com/influxdata/influxdb1-client/v2"
)

// Config InfluxDB 1.x 连接配置。
type Config struct {
	Enable   bool
	Addr     string
	Username string
	Password string
	Database string
	Timeout  time.Duration
}

// Client InfluxDB 1.x 长连接客户端。
type Client struct {
	config   influx.HTTPConfig
	database string
	cli      influx.Client
	mu       sync.RWMutex
	stopCh   chan struct{}
	reconCh  chan struct{}
	disabled bool
}

// New 创建并建立连接；失败时后台重试。
func New(ctx context.Context, cfg Config) *Client {
	c := &Client{
		config: influx.HTTPConfig{
			Addr:     cfg.Addr,
			Username: cfg.Username,
			Password: cfg.Password,
			Timeout:  cfg.Timeout,
		},
		database: cfg.Database,
		stopCh:   make(chan struct{}),
		reconCh:  make(chan struct{}, 1),
	}
	if c.config.Timeout == 0 {
		c.config.Timeout = 30 * time.Second
	}
	if !cfg.Enable {
		c.disabled = true
		return c
	}

	if err := c.connect(); err != nil {
		logx.S.Warnf("influx 初始连接失败: %v", err)
		c.tryReconnect()
	}
	go c.healthCheckLoop()
	return c
}

func (c *Client) connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cli != nil {
		c.cli.Close()
	}

	client, err := influx.NewHTTPClient(c.config)
	if err != nil {
		return err
	}
	if _, _, err = client.Ping(5 * time.Second); err != nil {
		client.Close()
		return err
	}
	c.cli = client
	return nil
}

func (c *Client) healthCheckLoop() {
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
				c.tryReconnect()
				continue
			}
			if _, _, err := client.Ping(5 * time.Second); err != nil {
				logx.S.Warnf("influx 连接丢失: %v", err)
				c.tryReconnect()
			}
		case <-c.reconCh:
			c.tryReconnect()
		}
	}
}

func (c *Client) tryReconnect() {
	const maxRetries = 3
	for i := 0; i < maxRetries; i++ {
		time.Sleep(time.Duration(i+1) * time.Second)
		if err := c.connect(); err == nil {
			logx.S.Infof("influx 重连成功")
			return
		}
	}
	logx.S.Warnf("influx 多次重连失败")
}

// WritePoints 批量写入数据点。
func (c *Client) WritePoints(points []*influx.Point, db string) error {
	bp, err := influx.NewBatchPoints(influx.BatchPointsConfig{Database: db})
	if err != nil {
		return err
	}
	bp.AddPoints(points)

	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cli.Write(bp)
}

// Query 执行查询语句，返回完整响应。
func (c *Client) Query(q influx.Query) (*influx.Response, error) {
	if c.disabled {
		return nil, nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.cli == nil {
		return nil, nil
	}
	return c.cli.Query(q)
}

// QueryString 按 SQL 字符串执行查询。
func (c *Client) QueryString(sql string) (*influx.Response, error) {
	return c.Query(influx.NewQuery(sql, c.database, ""))
}

// WritePoint 写入单个数据点。
func (c *Client) WritePoint(point *influx.Point, db string) error {
	return c.WritePoints([]*influx.Point{point}, db)
}

// ClientIsExit 连接是否可用（保留原命名语义，供调用方判断）。
func (c *Client) ClientIsExit() bool {
	if c.disabled {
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
