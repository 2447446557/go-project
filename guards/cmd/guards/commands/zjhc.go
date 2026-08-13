package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/zjhc"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

// newZjhcCmd zjhc 子命令：浙江弘倡三相表采集。
func newZjhcCmd(ctx context.Context) *cobra.Command {
	var confPath string
	cmd := &cobra.Command{
		Use:   "zjhc",
		Short: "浙江弘倡三相表采集（原 zjhcAgent）：TCP 收表计数据解析上报",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := zjhc.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("zjhc 配置解析失败: %w", err)
			}
			logx.Init(logx.Config{Level: v.GetString("logLevel")})

			runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc := zjhc.New(cfg)
			if err := svc.LoadChannelMap(); err != nil {
				return err
			}
			return svc.Run(runCtx)
		},
	}
	cmd.Flags().StringVar(&confPath, "conf", "config.yaml", "配置文件路径")
	return cmd
}
