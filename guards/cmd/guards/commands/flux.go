package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/flux"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

// newFluxCmd flux 子命令：小时能耗上报。
// 用法：guards flux --conf=config.toml [日期] [模式|channel] [channel]
//   日期    指定重算日期（2006-01-02），缺省为实时模式
//   模式    fix=补数据模式，其它值视为 channel
//   channel 仅处理指定 channel
func newFluxCmd(ctx context.Context) *cobra.Command {
	var confPath string
	cmd := &cobra.Command{
		Use:   "flux",
		Short: "小时能耗上报（原 fluxAgent）：Influx 小时数据计算差值提交平台",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := flux.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("flux 配置解析失败: %w", err)
			}
			logx.Init(logx.Config{Level: v.GetString("logLevel")})

			runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc := flux.New(cfg)
			svc.SetArgs(args)
			return svc.Run(runCtx)
		},
	}
	cmd.Flags().StringVar(&confPath, "conf", "config.toml", "配置文件路径")
	return cmd
}
