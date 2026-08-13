package commands

import (
	"context"

	"github.com/spf13/cobra"
)

// newNbCmd nb 子命令：NB 电表守护（占位，待迁移）。
func newNbCmd(ctx context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "nb",
		Short: "NB 电表守护（原 nbAgent，待迁移）",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
}
