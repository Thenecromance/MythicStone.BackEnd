package zapModule

import (
	"fmt"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func defaultConfig() {
	viper.SetDefault("zap.level", "debug")
	viper.SetDefault("zap.development", false)
	viper.SetDefault("zap.encoding", "console")
	viper.SetDefault("zap.outputPaths", []string{"stdout", "./zap.log"})
	viper.SetDefault("zap.errorOutputPaths", []string{"stderr"})
	viper.SetDefault("zap.disableStacktrace", false)
	viper.SetDefault("zap.disableCaller", false)
	viper.SetDefault("zap.initialFields", map[string]interface{}{"app": "myapp"})
	viper.SetDefault("zap.encoderConfig.messageKey", "msg")
	viper.SetDefault("zap.encoderConfig.levelKey", "level")
	viper.SetDefault("zap.encoderConfig.timeKey", "ts")
	viper.SetDefault("zap.encoderConfig.levelEncoder", "lowercase")
	viper.SetDefault("zap.encoderConfig.nameKey", "logger")
}

func parseLevel() zap.AtomicLevel {
	lvl, err := zap.ParseAtomicLevel(viper.GetString("zap.level"))
	if err != nil {
		lvl = zap.NewAtomicLevelAt(zap.DebugLevel)
	}
	return lvl
}

func getConfig() zap.Config {
	// temp use this way to avoid none config for zap, or overwrite config setting
	if res := viper.GetString("zap.level"); res == "" {

		fmt.Println("zap config not found, use default config")
		defaultConfig()
		// todo : maybe we should not write config at here
		// update to current config
		// but is that true??

		/*
			@see: https://github.com/spf13/viper?tab=readme-ov-file#writing-config-files
			As a rule of the thumb, everything marked with safe won't overwrite any file, but just create if not existent, whilst the default behavior is to create or truncate.
		*/
		viper.WriteConfig()
	}

	return zap.Config{
		Level:             parseLevel(),
		Development:       viper.GetBool("zap.development"),
		Encoding:          viper.GetString("zap.encoding"),
		OutputPaths:       viper.GetStringSlice("zap.outputPaths"),
		ErrorOutputPaths:  viper.GetStringSlice("zap.errorOutputPaths"),
		DisableStacktrace: viper.GetBool("zap.disableStacktrace"),
		DisableCaller:     viper.GetBool("zap.disableCaller"),
		InitialFields:     viper.GetStringMap("zap.initialFields"),
		EncoderConfig: zapcore.EncoderConfig{
			MessageKey: viper.GetString("zap.encoderConfig.messageKey"),
			LevelKey:   viper.GetString("zap.encoderConfig.levelKey"),
			NameKey:    viper.GetString("zap.encoderConfig.nameKey"),
		},
		// InitialFields:     viper.GetStringMap("zap.initialFields"),
	}
}
