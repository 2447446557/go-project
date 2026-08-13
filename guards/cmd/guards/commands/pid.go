package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/pid"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

// newPidCmd pid 子命令：PID 温控。
func newPidCmd(ctx context.Context) *cobra.Command {
	var confPath string
	cmd := &cobra.Command{
		Use:   "pid",
		Short: "PID 温控（原 pidAgent）：读 Redis 过程量 → PID 计算 → Modbus 暴露参数",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := pid.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("pid 配置解析失败: %w", err)
			}
			logx.Init(logx.Config{Level: v.GetString("log")})

			runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc := pid.New(cfg)
			return svc.Run(runCtx)
		},
	}
	cmd.Flags().StringVar(&confPath, "conf", "config.toml", "配置文件路径")
	return cmd
}
