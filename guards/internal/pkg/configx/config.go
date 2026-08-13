// Package configx 统一配置加载：viper，兼容 toml / yaml / json。
// 替代原各 agent 中 gf g.Cfg() / beego 配置 / 手写解析混用的局面。
package configx

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Load 从指定文件加载配置。ext 可省略（根据文件后缀自动识别）。
// 返回可直接访问的 viper 实例；默认键分隔符用 "."，与旧配置层级一致。
func Load(path string) (*viper.Viper, error) {
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件 %s 失败: %w", path, err)
	}
	return v, nil
}

// LoadWithEnv 从指定文件加载配置，并允许环境变量覆盖（前缀 prefix，如 GUARDS_）。
// 环境变量名规则：GUARDS_MQTT_BROKER 覆盖配置项 mqtt.broker。
func LoadWithEnv(path, prefix string) (*viper.Viper, error) {
	v, err := Load(path)
	if err != nil {
		return nil, err
	}
	v.SetEnvPrefix(prefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	return v, nil
}
