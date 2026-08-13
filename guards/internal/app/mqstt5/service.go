package mqstt5

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/influxx"
	"github.com/baiqingenergy/guards/internal/pkg/influxx3"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/baiqingenergy/guards/internal/pkg/messagex"
	"github.com/baiqingenergy/guards/internal/pkg/mqttx"
	"github.com/baiqingenergy/guards/internal/pkg/mysqlx"
	"github.com/redis/go-redis/v9"
)

// Service mqstt5 服务实例。
type Service struct {
	cfg *Config

	flux       *influxx.Client  // InfluxDB 1.x
	flux3      *influxx3.Client // InfluxDB 3.x
	mysql      *mysqlx.DBWrapper
	redis      *redis.Client // 默认实例（最新实时数据）
	redisMsg   *redis.Client // message 实例（状态列表）
	msgClient  *messagex.Client
	msgEnabled bool // dataEnable 或 statusEnable

	qm      *QueueManager
	mqttCli *mqttx.Client

	opsCode    map[string]string // 运维项目 id 映射
	opsEnabled bool
	projDB     map[string]string // 项目 id → influx 数据库
	projEnable bool

	// 备份库（bakEnable==1 时启用，随 1.x 主库同步写入）
	bakFlux  *influxx.Client
	bakDBNum int // 0: 关闭 1: 启用（兼容旧配置 int 语义）

	msgDataTopic string
	msgChangeT   map[string]string // st/sc/sf → 变更主题

	mu sync.Mutex
}

// New 组装服务：按旧 main.go 初始化顺序建立各组件。
func New(ctx context.Context, cfg *Config) *Service {
	s := &Service{
		cfg:          cfg,
		opsCode:      cfg.Ops.Code,
		opsEnabled:   cfg.Ops.Enable == 1,
		projDB:       cfg.Project.Database,
		projEnable:   cfg.Project.Enable == 1,
		msgDataTopic: cfg.Message.Topic.DataTopic,
		msgChangeT: map[string]string{
			"st": cfg.Message.Topic.StChangeTopic,
			"sc": cfg.Message.Topic.ScChangeTopic,
			"sf": cfg.Message.Topic.SfChangeTopic,
		},
	}

	// InfluxDB 1.x 长连接
	s.flux = influxx.New(ctx, influxx.Config{
		Enable:   cfg.Flux.Enable,
		Addr:     cfg.Flux.Host,
		Username: cfg.Flux.User,
		Password: cfg.Flux.Password,
		Database: cfg.Flux.Dbname,
		Timeout:  30 * time.Second,
	})
	// 备份库
	if cfg.Flux.BakEnable == 1 {
		s.bakFlux = influxx.New(ctx, influxx.Config{
			Enable:   true,
			Addr:     cfg.Flux.BakHost,
			Username: cfg.Flux.BakUser,
			Password: cfg.Flux.BakPasswd,
			Database: cfg.Flux.BakDbname,
			Timeout:  30 * time.Second,
		})
	}

	// InfluxDB 3.x
	s.flux3 = influxx3.New(ctx, influxx3.Config{
		Enable:   cfg.InfluxDB3.Enable,
		Host:     cfg.InfluxDB3.Host,
		Token:    cfg.InfluxDB3.Token,
		Database: cfg.InfluxDB3.Database,
	})

	// MySQL（data_lost）
	if cfg.MySQL.Enable == 1 && cfg.MySQL.Host != "" {
		dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?loc=Local&charset=utf8mb4&parseTime=True",
			cfg.MySQL.User, cfg.MySQL.Password, cfg.MySQL.Host, cfg.MySQL.DbName)
		if db, err := mysqlx.NewDBWrapper(dsn); err != nil {
			logx.S.Errorf("初始化数据库连接失败: %v", err)
		} else {
			s.mysql = db
		}
	}

	// Redis（默认 + message 实例）
	s.redis = redis.NewClient(&redis.Options{
		Addr: cfg.Redis.Default.Address,
		DB:   cfg.Redis.Default.DB,
	})
	if cfg.Redis.Message.Address != "" {
		s.redisMsg = redis.NewClient(&redis.Options{
			Addr: cfg.Redis.Message.Address,
			DB:   cfg.Redis.Message.DB,
		})
	} else {
		s.redisMsg = s.redis
	}

	// 消息中心
	s.msgClient = messagex.New(messagex.Config{
		User:   cfg.Message.User,
		Ip:     cfg.Message.Ip,
		Secret: cfg.Message.Secret,
	})
	s.msgEnabled = cfg.Message.DataEnable == 1 || cfg.Message.StatusEnable == 1

	s.qm = NewQueueManager(s)
	return s
}

// RedisEnabled 是否启用 Redis 实时数据。
func (s *Service) RedisEnabled() bool { return s.cfg.Redis.Enable == 1 }

// RedisProjectEnabled 是否按项目隔离 Redis key。
func (s *Service) RedisProjectEnabled() bool { return s.cfg.Redis.ProjectEnable == 1 }

// Run 启动：队列批量落盘 + MQTT 订阅，阻塞直到 ctx 取消。
func (s *Service) Run(ctx context.Context) error {
	s.qm.Start(ctx)

	if s.cfg.MQTT.Enable == 0 {
		logx.S.Warnf("mqtt 未启用，mqstt5 无数据源")
		<-ctx.Done()
		return nil
	}

	client, err := mqttx.NewWithHandler(ctx, mqttx.Config{
		Broker:    s.cfg.MQTT.Broker,
		ClientID:  s.cfg.MQTT.ClientID,
		UserName:  s.cfg.MQTT.UserName,
		Password:  s.cfg.MQTT.Password,
		Topics:    s.cfg.MQTT.DataTopic,
		KeepAlive: 180,
	}, func(topic string, payload []byte) {
		s.dataProcess(ctx, topic, payload)
	})
	if err != nil {
		return err
	}
	s.mqttCli = client
	logx.S.Infof("mqstt5 启动完成，订阅主题: %v", s.cfg.MQTT.DataTopic)
	<-ctx.Done()
	return nil
}
