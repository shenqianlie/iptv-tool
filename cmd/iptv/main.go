package main

import (
	"context"
	"iptv/cmd/iptv/cmds"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func main() {
	defer func() {
		_ = zap.L().Sync()
	}()

	cobra.CheckErr(cmds.NewRootCLI().ExecuteContext(context.Background()))
}
