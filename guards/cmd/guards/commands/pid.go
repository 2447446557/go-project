package commands

import (
	"context"

	"github.com/spf13/cobra"
)

// newPidCmd pid 子命令：PID 温控（占位，待迁移）。
func newPidCmd(ctx context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "pid",
		Short: "PID 温控（原 pidAgent，待迁移）",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
}
