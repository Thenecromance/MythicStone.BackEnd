package zapModule

import "github.com/spf13/viper"

func defaultConfig() {
	viper.SetDefault("logger.level", "info")
	viper.SetDefault("logger.format", "json")
	viper.SetDefault("logger.output", "stdout")
	viper.SetDefault("logger.errorOutput", "stderr")
	viper.SetDefault("logger.encoding", "json")

	viper.SetDefault("logger.timeFormat", "2006-01-02 15:04:05")
	viper.SetDefault("logger.stacktraceLevel", "error")
	viper.SetDefault("logger.prefix", "app")
}

func init() {
	defaultConfig()
}
