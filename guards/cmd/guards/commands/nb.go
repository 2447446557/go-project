package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/nb"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

// newNbCmd nb 子命令：NB 电表守护。
func newNbCmd(ctx context.Context) *cobra.Command {
	var confPath string
	cmd := &cobra.Command{
		Use:   "nb",
		Short: "NB 电表守护（原 nbAgent）：TCP 接 NB 表心跳/召测，Checkin 平台取指令",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := nb.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("nb 配置解析失败: %w", err)
			}
			logx.Init(logx.Config{Level: v.GetString("logLevel")})

			runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc := nb.New(cfg)
			return svc.Run(runCtx)
		},
	}
	cmd.Flags().StringVar(&confPath, "conf", "config.toml", "配置文件路径")
	return cmd
}
