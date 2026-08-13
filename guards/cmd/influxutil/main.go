// influxutil 独立运维工具：Influx 设备在线状态查询（原 influxUtil）。
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/baiqingenergy/guards/internal/app/influxutil"
	"github.com/baiqingenergy/guards/internal/pkg/configx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/cobra"
)

func main() {
	var confPath string
	root := &cobra.Command{
		Use:   "influxutil",
		Short: "Influx 设备在线状态查询工具",
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := configx.Load(confPath)
			if err != nil {
				return err
			}
			cfg, err := influxutil.LoadConfig(v)
			if err != nil {
				return fmt.Errorf("配置解析失败: %w", err)
			}
			logx.Init(logx.Config{Level: v.GetString("logger.level")})

			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			svc := influxutil.New(cfg)
			return svc.Run(ctx)
		},
	}
	root.Flags().StringVar(&confPath, "conf", "config.toml", "配置文件路径")
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
