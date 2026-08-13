package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/usr"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

// newUsrCmd usr 子命令：有人串口电表采集。
func newUsrCmd(ctx context.Context) *cobra.Command {
	var confPath string
	cmd := &cobra.Command{
		Use:   "usr",
		Short: "有人串口电表采集（原 usrAgent）：经有人云 MQTT 透传抄读电表",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := usr.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("usr 配置解析失败: %w", err)
			}
			logx.Init(logx.Config{Level: v.GetString("logLevel")})

			runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc := usr.New(cfg)
			if err := svc.LoadEquipment(); err != nil {
				return err
			}
			return svc.Run(runCtx)
		},
	}
	cmd.Flags().StringVar(&confPath, "conf", "config.toml", "配置文件路径")
	return cmd
}
