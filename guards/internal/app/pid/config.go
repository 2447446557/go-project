// Package pid PID 温控（原 pidAgent）。
// 读 Redis 过程量温度，PID 计算输出，写回 Redis；ModbusTCP server
// 暴露/调节 PID 参数（Holding 寄存器 10-14），供 PLC/触摸屏交互。
package pid

import (
	"time"

	"github.com/spf13/viper"
)

// parameters PID 参数（对应配置 [pid] 段，寄存器 10-14 可动态调节）。
type parameters struct {
	Kp            int // 比例系数（除以100）
	Ki            int // 积分系数（除以100）
	Kd            int // 微分系数（除以100）
	Ts            int // 采样周期（秒）
	Sv            int // 目标值（除以10）
	TempPrecision int // 温度精度（除以10）
}

// PARA 全局 PID 参数（Modbus 写寄存器时同步更新）。
var PARA parameters

// Config 配置（对应旧 config.toml）。
type Config struct {
	Log    string      `mapstructure:"log"`
	PID    PIDConfig   `mapstructure:"pid"`
	Mbserver MbserverConfig `mapstructure:"mbserver"`
	Redis  RedisConfig `mapstructure:"redis"`
}

// PIDConfig 对应 [pid] 段。
type PIDConfig struct {
	CvChannel    string  `mapstructure:"cvChannel"`
	SvChannel    string  `mapstructure:"svChannel"`
	Kp           int     `mapstructure:"Kp"`
	Ki           int     `mapstructure:"Ki"`
	Kd           int     `mapstructure:"Kd"`
	Ts           int     `mapstructure:"Ts"`
	OutHighLimit float64 `mapstructure:"outHighLimit"`
	OutLowLimit  float64 `mapstructure:"outLowLimit"`
	Precision    float64 `mapstructure:"precision"`
	TempPrecision int    `mapstructure:"tempPrecision"`
	Sv           int     `mapstructure:"Sv"`
}

// MbserverConfig 对应 [mbserver] 段。
type MbserverConfig struct {
	ServerURL string `mapstructure:"serverURL"`
}

// RedisConfig 对应 [redis] 段。
type RedisConfig struct {
	Default string `mapstructure:"default"`
	Session string `mapstructure:"session"`
}

// LoadConfig 从 viper 加载配置并初始化全局 PARA。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	if cfg.Mbserver.ServerURL == "" {
		cfg.Mbserver.ServerURL = "127.0.0.1:8502"
	}
	if cfg.PID.TempPrecision == 0 {
		cfg.PID.TempPrecision = 2
	}
	PARA = parameters{
		Kp:            cfg.PID.Kp,
		Ki:            cfg.PID.Ki,
		Kd:            cfg.PID.Kd,
		Ts:            cfg.PID.Ts,
		Sv:            cfg.PID.Sv,
		TempPrecision: cfg.PID.TempPrecision,
	}
	return cfg, nil
}

// BatchInterval 采样周期。
func (c *Config) BatchInterval() time.Duration {
	return time.Duration(c.PID.Ts) * time.Second
}
