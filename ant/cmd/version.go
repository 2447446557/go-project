package cmd

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	AppName   = "ant"
	Version   = "dev"
	CommitID  = "latest"
	BuiltTime = "just now"
)

var versionCmd = &gcmd.Command{
	Name:  "version",
	Brief: "show version of ant",
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		fmt.Println(AppName, Version, CommitID, "@", BuiltTime)
		fmt.Println("powered by Baiqing Energy")
		return nil
	},
}

func initVersion() {
	rootCmd.AddCommand(versionCmd)
}
