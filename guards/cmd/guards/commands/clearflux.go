package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/clearflux"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

// newClearFluxCmd clearflux 子命令：Influx 数据清洗。
// 用法：guards clearflux --conf=config.toml [日期] [channel]
//   日期    清洗基准日（2006-01-02），缺省为今天
//   channel 仅清洗指定 channel
func newClearFluxCmd(ctx context.Context) *cobra.Command {
	var confPath string
	cmd := &cobra.Command{
		Use:   "clearflux",
		Short: "Influx 数据清洗（原 clearFluxAgent）：空洞检测 + 线性插值补点",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := clearflux.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("clearflux 配置解析失败: %w", err)
			}
			logx.Init(logx.Config{Level: v.GetString("logLevel")})

			runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc := clearflux.New(cfg)
			svc.SetArgs(args)
			return svc.Run(runCtx)
		},
	}
	cmd.Flags().StringVar(&confPath, "conf", "config.toml", "配置文件路径")
	return cmd
}
