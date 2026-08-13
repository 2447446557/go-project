package mqstt5

import (
	"testing"

	"github.com/baiqingenergy/guards/internal/pkg/configx"
)

// TestLoadConfig_OldFormat 验证旧 mqSttAgent5 config.toml 可被新配置结构完整解析
func TestLoadConfig_OldFormat(t *testing.T) {
	v, err := configx.Load("../../../config/mqstt5.example.toml")
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	cfg, err := LoadConfig(v)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if cfg.MQTT.Broker != "mqtt://10.253.253.247:1883" {
		t.Errorf("MQTT.Broker = %s", cfg.MQTT.Broker)
	}
	if cfg.MQTT.ClientID != "sttAgent-231-test" {
		t.Errorf("MQTT.ClientID = %s", cfg.MQTT.ClientID)
	}
	if len(cfg.MQTT.DataTopic) != 3 {
		t.Errorf("DataTopic = %v", cfg.MQTT.DataTopic)
	}
	if !cfg.Flux.Enable || cfg.Flux.Host != "http://10.253.253.248:8086" {
		t.Errorf("Flux = %+v", cfg.Flux)
	}
	if !cfg.InfluxDB3.Enable || cfg.InfluxDB3.Database != "dirac_2d" {
		t.Errorf("InfluxDB3 = %+v", cfg.InfluxDB3)
	}
	if cfg.Redis.Default.Address != "127.0.0.1:6379" || cfg.Redis.Default.DB != 2 {
		t.Errorf("Redis.Default = %+v", cfg.Redis.Default)
	}
	if cfg.Redis.Message.DB != 1 {
		t.Errorf("Redis.Message = %+v", cfg.Redis.Message)
	}
	if cfg.Message.Ip != "10.253.253.248:8000" {
		t.Errorf("Message.Ip = %s", cfg.Message.Ip)
	}
	if cfg.Message.Topic.StChangeTopic == "" {
		t.Errorf("Message.Topic = %+v", cfg.Message.Topic)
	}
	if cfg.MySQL.Table != "data_lost" {
		t.Errorf("MySQL.Table = %s", cfg.MySQL.Table)
	}
	if cfg.Interval != 5 {
		t.Errorf("Interval = %d", cfg.Interval)
	}
}
