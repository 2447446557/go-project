package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/mqstt5"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

// newMqstt5Cmd mqstt5 子命令：实时入库核心。
func newMqstt5Cmd(ctx context.Context) *cobra.Command {
	var confPath string
	cmd := &cobra.Command{
		Use:   "mqstt5",
		Short: "实时入库核心（原 mqSttAgent5）：MQTT v5 共享订阅 → Influx 1.x/3.x 双写 + Redis + MySQL",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := mqstt5.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("mqstt5 配置解析失败: %w", err)
			}
			// 日志初始化（默认输出到控制台）
			logx.Init(logx.Config{Level: cfg.LogLevel})

			runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc := mqstt5.New(runCtx, cfg)
			return svc.Run(runCtx)
		},
	}
	cmd.Flags().StringVar(&confPath, "conf", "config.toml", "配置文件路径")
	return cmd
}
