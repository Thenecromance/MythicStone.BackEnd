package initialize

import (
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

func initConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			viper.SafeWriteConfig()
			// config file not found; ignore error if desired
		} else {
			// config file was found but another error was produced
			panic(err)
		}
	}

	// when the config file changes, read it again
	viper.OnConfigChange(func(e fsnotify.Event) {
		if err := viper.ReadInConfig(); err != nil {
			panic(err)
		}
	})
	viper.WatchConfig()
}
