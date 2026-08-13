// guards 统一入口：一个二进制，多个子命令（同端服务合并）。
// 用法：guards <子命令> --conf=config.toml
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/baiqingenergy/guards/cmd/guards/commands"
)

func main() {
	ctx := context.Background()
	root := commands.NewRootCmd(ctx)
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
