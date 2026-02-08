package logger

import (
	"MythicStone/Interface"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var instance *Module

type Module struct {
	logger *zap.Logger
	sugar  *zap.SugaredLogger
}

// Logger returns the underlying zap.Logger instance.
func (m *Module) Logger() *zap.Logger {
	return m.logger
}

// SugaredLogger returns the zap.SugaredLogger instance for structured logging.
func (m *Module) SugaredLogger() *zap.SugaredLogger {
	return m.sugar
}

func (m *Module) GetLoggerByName(name string) Interface.Logger {
	return m.SugaredLogger().Named(fmt.Sprintf("[%s]", name))
}

func (m *Module) GetLogger() Interface.Logger {
	return m.sugar
}

func createFiles(list []string) error {
	for _, v := range list {
		if v == "stdout" {
			continue
		} else if v == "stderr" {
			continue
		} else {
			// real files
			//create if not exist

			// remove the file name from the path
			// and create the directory if it doesn't exist
			idx := strings.LastIndex(v, "/")

			os.MkdirAll(v[:idx], os.ModePerm)
			_, err := os.OpenFile(v, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
			if err != nil {
				return fmt.Errorf("failed to open log file: %v", err)
			}

			//append if exist
		}
	}
	return nil
}
func parseLevel(level string) zapcore.Level {
	switch strings.ToLower(level) {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "dpanic":
		return zapcore.DPanicLevel
	case "panic":
		return zapcore.PanicLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		return zapcore.DebugLevel
	}
}

func (m *Module) onStart(ctx context.Context) error {

	var config struct {
		Logger struct {
			Level           string   `mapstructure:"level"`
			Format          string   `mapstructure:"format"`
			Output          []string `mapstructure:"output"`
			ErrorOutput     []string `mapstructure:"errorOutput"`
			Encoding        string   `mapstructure:"encoding"`
			TimeFormat      string   `mapstructure:"timeFormat"`
			StacktraceLevel string   `mapstructure:"stacktraceLevel"`
		} `mapstructure:"logger"`
	}

	if err := viper.Unmarshal(&config); err != nil {
		return err
	}
	if err := createFiles(config.Logger.Output); err != nil {
		return err
	}
	if err := createFiles(config.Logger.ErrorOutput); err != nil {
		return err
	}

	c := zap.Config{}

	c.Level = zap.NewAtomicLevelAt(parseLevel(config.Logger.Level))
	c.Encoding = config.Logger.Encoding
	c.EncoderConfig = zap.NewProductionEncoderConfig()
	c.EncoderConfig.TimeKey = config.Logger.TimeFormat
	c.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	c.OutputPaths = config.Logger.Output
	c.ErrorOutputPaths = config.Logger.ErrorOutput
	c.EncoderConfig.FunctionKey = "func"

	m.logger = zap.Must(c.Build())

	m.sugar = m.logger.Sugar()

	return nil
}

func GetLogger() Interface.Logger {
	if instance == nil {
		instance = &Module{}
		instance.onStart(context.Background())
	}
	return instance.GetLogger()
}

func GetLoggerByName(name string) Interface.Logger {
	if instance == nil {
		instance = &Module{}
		instance.onStart(context.Background())
	}
	return instance.GetLoggerByName(name)
}
