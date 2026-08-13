package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/datarecovery"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

// newDataRecoveryCmd datarecovery 子命令：丢数补发。
func newDataRecoveryCmd(ctx context.Context) *cobra.Command {
	var confPath string
	cmd := &cobra.Command{
		Use:   "datarecovery",
		Short: "丢数补发（原 dataRecovery）：扫 data_lost 原样重发 MQTT",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := datarecovery.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("datarecovery 配置解析失败: %w", err)
			}
			logx.Init(logx.Config{Level: v.GetString("logger.level")})

			runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc, err := datarecovery.New(cfg)
			if err != nil {
				return err
			}
			if svc == nil {
				return fmt.Errorf("datarecovery 数据库未配置")
			}
			return svc.Run(runCtx)
		},
	}
	cmd.Flags().StringVar(&confPath, "conf", "config.yaml", "配置文件路径")
	return cmd
}
