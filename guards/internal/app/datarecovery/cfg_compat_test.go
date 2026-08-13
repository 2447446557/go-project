package datarecovery

import (
	"testing"

	"github.com/baiqingenergy/guards/internal/pkg/configx"
)

// TestLoadConfig_OldFormat 验证旧 dataRecovery config.yaml 可被新配置结构完整解析
func TestLoadConfig_OldFormat(t *testing.T) {
	v, err := configx.Load("../../../config/datarecovery.example.yaml")
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	cfg, err := LoadConfig(v)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if cfg.MQTT.Broker != "tcp://10.253.253.247:1883" {
		t.Errorf("MQTT.Broker = %s", cfg.MQTT.Broker)
	}
	if cfg.MQTT.ClientID != "data-recovery" {
		t.Errorf("MQTT.ClientID = %s", cfg.MQTT.ClientID)
	}
	if cfg.DSN != "mysql:root:ZhongHTK0701@tcp(10.253.253.247:3306)/dirac_dev?loc=Local" {
		t.Errorf("DSN = %s", cfg.DSN)
	}
	if !cfg.Data.Deal || !cfg.Data.Delete {
		t.Errorf("Data = %+v", cfg.Data)
	}
	if cfg.Table != "data_lost" {
		t.Errorf("Table = %s", cfg.Table)
	}
}
