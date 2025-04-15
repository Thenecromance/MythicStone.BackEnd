package zapModule

import (
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func (m *Module) initialize() error {
	viper.SetDefault("logger.level", "info")
	viper.SetDefault("logger.format", "json")
	viper.SetDefault("logger.output", "stdout")
	viper.SetDefault("logger.encoding", "json")
	viper.SetDefault("logger.timeFormat", "2006-01-02 15:04:05")
	viper.SetDefault("logger.stacktraceLevel", "error")

	m.logger, _ = zap.NewDevelopment()
	m.sugar = m.logger.Sugar()

	return nil
}
