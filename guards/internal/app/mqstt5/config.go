// Package mqstt5 实时入库核心（原 mqSttAgent5）。
// MQTT v5 共享订阅实时主题，解析 STT/URICP，批量写 InfluxDB 1.x+3.x 双写、
// Redis 最新值/状态列表，失败留存 MySQL data_lost。
package mqstt5

import (
	"time"

	"github.com/spf13/viper"
)

// Config mqstt5 服务配置，字段与旧 config.toml 完全对应（线上配置零改动）。
type Config struct {
	LogLevel  string
	Interval  int           // 落盘周期（秒）
	MQTT      MQTTConfig    `mapstructure:"mqtt"`
	MySQL     MySQLConfig   `mapstructure:"mysql"`
	Flux      FluxConfig    `mapstructure:"flux"`
	InfluxDB3 Influx3Config `mapstructure:"influxdb3"`
	Redis     RedisConfig   `mapstructure:"redis"`
	Message   MessageConfig `mapstructure:"message"`
	Ops       OpsConfig     `mapstructure:"ops"`
	Project   ProjectConfig `mapstructure:"project"`
}

// MQTTConfig 对应 [mqtt] 段。
type MQTTConfig struct {
	Enable      int      `mapstructure:"enable"`
	Broker      string   `mapstructure:"broker"`
	ClientID    string   `mapstructure:"clientId"`
	DataTopic   []string `mapstructure:"dataTopic"`
	ClientCount int      `mapstructure:"clientCount"`
	UserName    string   `mapstructure:"userName"`
	Password    string   `mapstructure:"password"`
}

// MySQLConfig 对应 [mysql] 段。
type MySQLConfig struct {
	Enable   int    `mapstructure:"enable"`
	Host     string `mapstructure:"host"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DbName   string `mapstructure:"dbname"`
	Table    string `mapstructure:"table"`
}

// FluxConfig 对应 [flux] 段（InfluxDB 1.x）。
type FluxConfig struct {
	Enable     bool   `mapstructure:"enable"`
	Host       string `mapstructure:"host"`
	User       string `mapstructure:"user"`
	Password   string `mapstructure:"password"`
	Dbname     string `mapstructure:"dbname"`
	BakEnable  int    `mapstructure:"bakEnable"`
	BakHost    string `mapstructure:"bakHost"`
	BakUser    string `mapstructure:"bakUser"`
	BakPasswd  string `mapstructure:"bakPassword"`
	BakDbname  string `mapstructure:"bakDbname"`
}

// Influx3Config 对应 [influxdb3] 段。
type Influx3Config struct {
	Enable   bool   `mapstructure:"enable"`
	Host     string `mapstructure:"host"`
	Token    string `mapstructure:"token"`
	Database string `mapstructure:"database"`
}

// RedisConfig 对应 [redis] 段。
type RedisConfig struct {
	Enable        int `mapstructure:"enable"`
	ProjectEnable int `mapstructure:"projectEnable"`
	Default       RedisInstanceConfig `mapstructure:"default"`
	Message       RedisInstanceConfig `mapstructure:"message"`
}

// RedisInstanceConfig 单个 Redis 实例。
type RedisInstanceConfig struct {
	Address string `mapstructure:"address"`
	DB      int    `mapstructure:"db"`
}

// MessageConfig 对应 [message] 段。
type MessageConfig struct {
	DataEnable   int               `mapstructure:"dataEnable"`
	StatusEnable int               `mapstructure:"statusEnable"`
	Ip           string            `mapstructure:"ip"`
	User         string            `mapstructure:"user"`
	Secret       string            `mapstructure:"secret"`
	Topic        MessageTopicConfig `mapstructure:"topic"`
}

// MessageTopicConfig 对应 [message.topic] 段。
type MessageTopicConfig struct {
	DataTopic     string `mapstructure:"dataTopic"`
	StChangeTopic string `mapstructure:"stChangeTopic"`
	ScChangeTopic string `mapstructure:"scChangeTopic"`
	SfChangeTopic string `mapstructure:"sfChangeTopic"`
}

// OpsConfig 对应 [ops] 段（运维项目 id 映射）。
type OpsConfig struct {
	Enable int               `mapstructure:"enable"`
	Code   map[string]string `mapstructure:"code"`
}

// ProjectConfig 对应 [project] 段（项目 id → Influx 数据库映射）。
type ProjectConfig struct {
	Enable   int               `mapstructure:"enable"`
	Database map[string]string `mapstructure:"database"`
}

// LoadConfig 从 viper 实例加载配置。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 5
	}
	return cfg, nil
}

// BatchInterval 落盘周期。
func (c *Config) BatchInterval() time.Duration {
	return time.Duration(c.Interval) * time.Second
}
