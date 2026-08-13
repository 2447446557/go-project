package v3

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/InfluxCommunity/influxdb3-go/v2/influxdb3"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

//influxdb v3

type influxdb3Config struct {
	Enable   bool
	Host     string
	Token    string
	Database string
}

type InfluxDB3Client struct {
	client      *influxdb3.Client
	config      *influxdb3Config
	mu          sync.RWMutex
	stopChan    chan struct{}
	reconnectCh chan struct{}
}

var (
	Influxdb3Config         = &influxdb3Config{}
	InfluxDB3ClientInstance *InfluxDB3Client
)

func Init(ctx context.Context) {
	gcfg, err := g.Cfg().Get(ctx, "influxdb3")
	if err != nil {
		glog.Error(ctx, "influxdb3 config get err: ", err)
		return
	}
	err = gcfg.Scan(&Influxdb3Config)
	if err != nil {
		glog.Error(ctx, "influxdb3 config scan err: ", err)
		return
	}
}

func NewInfluxDBClient(ctx context.Context) {
	if !Influxdb3Config.Enable {
		return
	}

	InfluxDB3ClientInstance = &InfluxDB3Client{
		config:      Influxdb3Config,
		stopChan:    make(chan struct{}),
		reconnectCh: make(chan struct{}, 1),
	}

	if err := InfluxDB3ClientInstance.connect(ctx); err != nil {
		glog.Errorf(ctx, "InfluxDB 3.0 initial connection failed: %v", err)
		InfluxDB3ClientInstance.tryReconnect(ctx)
	}

	go InfluxDB3ClientInstance.healthCheckLoop(ctx)
}

// connect 内部连接方法
func (ic *InfluxDB3Client) connect(ctx context.Context) error {
	ic.mu.Lock()
	defer ic.mu.Unlock()

	if ic.client != nil {
		ic.client.Close()
	}

	client, err := influxdb3.New(influxdb3.ClientConfig{
		Host:     ic.config.Host,
		Token:    ic.config.Token,
		Database: ic.config.Database,
	})
	if err != nil {
		return err
	}

	ic.client = client
	glog.Info(ctx, "InfluxDB 3.0 client connected successfully")
	return nil
}

// healthCheckLoop 健康检查循环
func (ic *InfluxDB3Client) healthCheckLoop(ctx context.Context) {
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
				log.Println("InfluxDB 3.0 client is nil")
				ic.tryReconnect(ctx)
			}
		case <-ic.reconnectCh:
			ic.tryReconnect(ctx)
		}
	}
}

// tryReconnect 尝试重连
func (ic *InfluxDB3Client) tryReconnect(ctx context.Context) {
	const maxRetries = 3
	for i := 0; i < maxRetries; i++ {
		time.Sleep(time.Duration(i+1) * time.Second) // 指数退避
		if err := ic.connect(ctx); err == nil {
			log.Println("InfluxDB 3.0 reconnected successfully")
			return
		}
	}
	log.Println("InfluxDB 3.0 failed to reconnect after multiple attempts")
}

// WritePoints 批量写入数据点
func (ic *InfluxDB3Client) WritePoints(ctx context.Context, points []*influxdb3.Point, db ...string) (err error) {
	if !ic.config.Enable || ic.client == nil {
		return nil
	}

	ic.mu.RLock()
	client := ic.client
	ic.mu.RUnlock()

	if client == nil {
		return nil
	}

	// InfluxDB 3.0 支持批量写入
	if len(db) == 0 {
		err = client.WritePoints(ctx, points)
	} else {
		err = client.WritePoints(ctx, points, influxdb3.WithDatabase(db[0]))
	}

	if err != nil {
		// 如果写入失败，触发重连
		select {
		case ic.reconnectCh <- struct{}{}:
		default:
		}
		return err
	}

	return nil
}

// ClientIsExit 检查客户端是否存在
func (ic *InfluxDB3Client) ClientIsExit() bool {
	if !ic.config.Enable {
		return false
	}
	ic.mu.RLock()
	defer ic.mu.RUnlock()
	return ic.client != nil
}

// Close 关闭连接
func (ic *InfluxDB3Client) Close() {
	close(ic.stopChan)
	ic.mu.Lock()
	defer ic.mu.Unlock()
	if ic.client != nil {
		ic.client.Close()
		ic.client = nil
	}
}
