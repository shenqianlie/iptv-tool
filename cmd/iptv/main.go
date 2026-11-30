package main

import (
	"context"
	"iptv/cmd/iptv/cmds"
	"iptv/internal/pkg/logging"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func init() {
	// 初始化日志，仅输出到控制台
	err := logging.InitLogger(&logging.LogConfig{
		Level:    zapcore.InfoLevel,
		IsStdout: true,
	})
	if err != nil {
		panic(err)
	}
}

func main() {
	// L()：获取全局logger
	logger := zap.L()
	defer logger.Sync()

	cobra.CheckErr(cmds.NewRootCLI().ExecuteContext(context.Background()))
}
