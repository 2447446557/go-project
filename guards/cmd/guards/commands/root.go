// Package commands guards 子命令注册。
package commands

import (
	"context"

	"github.com/spf13/cobra"
)

// Version 版本信息（构建时经 ldflags 注入）。
var (
	AppName   = "guards"
	Version   = "dev"
	BuiltTime = ""
	CommitID  = ""
)

// NewRootCmd 创建根命令并注册全部子命令。
func NewRootCmd(ctx context.Context) *cobra.Command {
	root := &cobra.Command{
		Use:     "guards",
		Short:   "柏清能源 IoT 设备数据采集与处理统一服务",
		Long: `guards 是部署在机房端的设备数据服务合集（由 iot-guards 各 agent 合并而来）。
同一端（机房）的服务合并为一个二进制，用子命令区分：

  guards mqstt5       实时入库核心（MQTT → Influx/Redis/MySQL）
  guards datarecovery 丢数补发（扫 data_lost 重发 MQTT）
  guards usr          有人串口电表采集
  guards zjhc         浙江弘倡三相表采集
  guards nb           NB 电表守护
  guards pid          PID 温控
  guards flux         小时能耗上报
  guards clearflux    Influx 数据清洗

每个子命令用法：guards <name> --conf=<配置文件>`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
	}

	root.SetVersionTemplate("guards version {{.Version}}\n")
	registerCommands(ctx, root)
	return root
}

func registerCommands(ctx context.Context, root *cobra.Command) {
	root.AddCommand(newMqstt5Cmd(ctx))
	root.AddCommand(newDataRecoveryCmd(ctx))
	root.AddCommand(newUsrCmd(ctx))
	root.AddCommand(newZjhcCmd(ctx))
	root.AddCommand(newNbCmd(ctx))
	root.AddCommand(newPidCmd(ctx))
	root.AddCommand(newFluxCmd(ctx))
	root.AddCommand(newClearFluxCmd(ctx))
}
