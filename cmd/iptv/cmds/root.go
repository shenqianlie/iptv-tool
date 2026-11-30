package cmds

import (
	"iptv/internal/app/config"
	"iptv/internal/pkg/logging"
	"iptv/internal/pkg/util"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"go.uber.org/zap/zapcore"
)

var (
	cfgFile string
	logDir  string

	conf *config.Config
)

func init() {
	cobra.OnInitialize(initConfig)
}

func NewRootCLI() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "iptv",
		Short:         "IPTV工具",
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}

	rootCmd.AddCommand(NewKeyCLI())
	rootCmd.AddCommand(NewChannelCLI())
	rootCmd.AddCommand(NewServeCLI())
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "YAML配置文件的路径")
	rootCmd.PersistentFlags().StringVar(&logDir, "log-dir", "", "iptv.log的保存目录，缺省为程序所在目录，目录不存在时自动创建")

	return rootCmd
}

// initConfig 初始化配置
func initConfig() {
	currPath, err := util.GetCurrentAbPathByExecutable()
	cobra.CheckErr(err)

	if logDir == "" {
		logDir = currPath
	}
	if err = os.MkdirAll(logDir, 0755); err != nil {
		cobra.CheckErr(err)
	}

	// 初始化日志
	err = logging.InitLogger(&logging.LogConfig{
		Level:      zapcore.InfoLevel,
		FileName:   filepath.Join(logDir, "iptv.log"),
		MaxSize:    30,
		MaxBackups: 3,
		IsStdout:   true,
	})
	cobra.CheckErr(err)

	var fPath string
	if cfgFile != "" {
		// 使用命令参数中的配置文件
		fPath = cfgFile
	} else {
		fPath = filepath.Join(currPath, "config.yml")

		// 写入缺省配置文件
		if _, err = os.Stat(fPath); os.IsNotExist(err) {
			err = config.CreateDefaultCfg(fPath)
			cobra.CheckErr(err)
		}
	}

	// 读取配置文件
	conf, err = config.Load(fPath)
	cobra.CheckErr(err)
}
