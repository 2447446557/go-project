package flux

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/glog"

	influx "github.com/influxdata/influxdb1-client/v2"
)

type InfluxDBClient struct {
	config      influx.HTTPConfig
	client      influx.Client
	mu          sync.RWMutex
	stopChan    chan struct{}
	reconnectCh chan struct{}
}

var InfluxDbClient *InfluxDBClient

// NewInfluxDBClient 创建长连接客户端
func NewInfluxDBClient(ctx context.Context) {
	if !FLUXCONFIG.Enable {
		return
	}

	config := influx.HTTPConfig{
		Addr:     FLUXCONFIG.Addr,
		Username: FLUXCONFIG.username,
		Password: FLUXCONFIG.password,
		Timeout:  30 * time.Second, // 请求超时时间
	}

	InfluxDbClient = &InfluxDBClient{
		config:      config,
		stopChan:    make(chan struct{}),
		reconnectCh: make(chan struct{}, 1),
	}

	if err := InfluxDbClient.connect(); err != nil {
		glog.Printf(ctx, "Initial connection failed: %v", err)
		InfluxDbClient.tryReconnect()
	}

	go InfluxDbClient.healthCheckLoop()
}

// connect 内部连接方法
func (ic *InfluxDBClient) connect() error {
	ic.mu.Lock()
	defer ic.mu.Unlock()

	if ic.client != nil {
		ic.client.Close()
	}

	client, err := influx.NewHTTPClient(ic.config)
	if err != nil {
		return err
	}

	// 测试连接
	if _, _, err = client.Ping(5 * time.Second); err != nil {
		client.Close()
		return err
	}

	ic.client = client
	return nil
}

// healthCheckLoop 健康检查循环
func (ic *InfluxDBClient) healthCheckLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ic.stopChan:
			return
		case <-ticker.C:
			ic.mu.RLock()
			client := ic.client
			ic.mu.RUnlock()

			if client == nil {
				log.Println("client is nil")
				ic.tryReconnect()
			}

			if _, _, err := client.Ping(5 * time.Second); err != nil {
				log.Printf("Connection lost: %v", err)
				ic.tryReconnect()
			}
		case <-ic.reconnectCh:
			ic.tryReconnect()
		}
	}
}

// tryReconnect 尝试重连
func (ic *InfluxDBClient) tryReconnect() {
	const maxRetries = 3
	for i := 0; i < maxRetries; i++ {
		time.Sleep(time.Duration(i+1) * time.Second) // 指数退避
		if err := ic.connect(); err == nil {
			log.Println("Reconnected successfully")
			return
		}
	}
	log.Println("Failed to reconnect after multiple attempts")
}

// WritePoints 写入数据点
func (ic *InfluxDBClient) WritePoints(points []*influx.Point, db string) error {
	bp, err := influx.NewBatchPoints(influx.BatchPointsConfig{
		Database: db,
	})
	if err != nil {
		return err
	}

	bp.AddPoints(points)

	ic.mu.RLock()
	defer ic.mu.RUnlock()
	return ic.client.Write(bp)
}

// Close 关闭连接
func (ic *InfluxDBClient) Close() {
	close(ic.stopChan)
	ic.mu.Lock()
	defer ic.mu.Unlock()
	if ic.client != nil {
		ic.client.Close()
	}
}

// ClientIsExit 关闭连接
func (ic *InfluxDBClient) ClientIsExit() bool {
	if ic.client != nil {
		return true
	}
	return false
}
