// Package datarecovery 丢数补发（原 dataRecovery）。
// 把落盘失败存 MySQL data_lost 的消息重新经 MQTT 发回落盘服务，原样重发不重算。
package datarecovery

import (
	"context"
	"database/sql"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/baiqingenergy/guards/internal/pkg/mqttx"
	"github.com/baiqingenergy/guards/internal/pkg/mysqlx"
	"github.com/spf13/viper"
)

// Config datarecovery 配置（对应旧 config.yaml 的 mqtt / database / data 段）。
type Config struct {
	MQTT mqttx.Config `mapstructure:"mqtt"`
	// Data 处理开关
	Data DataConfig `mapstructure:"data"`
	// DSN 由 database.default.link 解析
	DSN string `mapstructure:"-"`
	// Table 数据表名（默认 data_lost）
	Table string `mapstructure:"table"`
}

// DataConfig 对应 [data] 段。
type DataConfig struct {
	Deal   bool `mapstructure:"deal"`
	Delete bool `mapstructure:"delete"`
}

const (
	batchNum = 100
	tableDef = "data_lost"
)

// Service datarecovery 服务。
type Service struct {
	cfg   *Config
	db    *mysqlx.DBWrapper
	mqtt  *mqttx.Client
	table string
}

// LoadConfig 从 viper 加载配置。
// 兼容旧 config.yaml：database.default.link 为 MySQL DSN，mqtt 段为连接配置。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	link := v.GetString("database.default.link")
	if link == "" {
		link = v.GetString("database.link")
	}
	cfg.DSN = link
	cfg.Table = v.GetString("data.table")
	if cfg.Table == "" {
		cfg.Table = tableDef
	}
	return cfg, nil
}

// New 创建服务。
func New(cfg *Config) (*Service, error) {
	s := &Service{cfg: cfg, table: cfg.Table}
	if cfg.DSN == "" {
		return nil, nil // 无数据库配置，不处理
	}
	db, err := mysqlx.NewDBWrapper(cfg.DSN)
	if err != nil {
		return nil, err
	}
	s.db = db
	return s, nil
}

// Run 启动：连接 MQTT，按配置执行数据补发/清理，阻塞直到 ctx 取消。
func (s *Service) Run(ctx context.Context) error {
	cli, err := mqttx.New(ctx, mqttx.Config{
		Broker:   s.cfg.MQTT.Broker,
		ClientID: s.cfg.MQTT.ClientID,
		UserName: s.cfg.MQTT.UserName,
		Password: s.cfg.MQTT.Password,
	})
	if err != nil {
		return err
	}
	if cli == nil {
		logx.S.Warnf("mqtt 未配置，datarecovery 无法重发")
		return nil
	}
	s.mqtt = cli
	defer cli.Close(ctx)

	if s.cfg.Data.Deal {
		s.dataDeal(ctx)
	}
	if s.cfg.Data.Delete {
		s.delData(ctx)
	}
	<-ctx.Done()
	return nil
}

// dataDeal 补发一轮：读 status=0 的数据（每批 100 条）原样重发 MQTT，成功标记 status=1。
// 与旧实现一致：处理完当前所有待补发数据后返回。
func (s *Service) dataDeal(ctx context.Context) {
	// 起始 id：取第一条 status=0 的记录
	var startID int64
	row := s.db.QueryRowContext(ctx, "SELECT id FROM "+s.table+" WHERE status = 0 ORDER BY id LIMIT 1")
	if err := row.Scan(&startID); err != nil && err != sql.ErrNoRows {
		logx.S.Errorf("查询起始 id 失败: %v", err)
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		rows, err := s.db.QueryContext(ctx,
			"SELECT id, topic, message FROM "+s.table+" WHERE status = 0 AND id >= ? ORDER BY id LIMIT ?",
			startID, batchNum)
		if err != nil {
			logx.S.Errorf("mysql 查询失败: %v", err)
			return
		}

		type lostInfo struct {
			id      int64
			topic   string
			message string
		}
		infos := make([]lostInfo, 0, batchNum)
		for rows.Next() {
			var it lostInfo
			if err := rows.Scan(&it.id, &it.topic, &it.message); err != nil {
				logx.S.Errorf("扫描数据失败: %v", err)
				rows.Close()
				return
			}
			infos = append(infos, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			logx.S.Errorf("遍历数据失败: %v", err)
			return
		}

		// 没有符合条件的数据时结束
		if len(infos) == 0 {
			return
		}
		startID += batchNum

		for _, info := range infos {
			if err := s.mqtt.Publish(ctx, info.topic, 0, []byte(info.message)); err != nil {
				logx.S.Errorf("重发失败 topic: %v, err: %v", info.topic, err)
				continue
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE "+s.table+" SET status = 1 WHERE id = ?", info.id); err != nil {
				logx.S.Errorf("标记已发送失败 id: %v, err: %v", info.id, err)
			}
		}
		time.Sleep(1 * time.Second)
	}
}

// delData 删除已处理完成的数据（执行一次，与旧实现一致）。
func (s *Service) delData(ctx context.Context) {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM "+s.table+" WHERE status = 1"); err != nil {
		logx.S.Errorf("删除已处理数据失败: %v", err)
	}
}
