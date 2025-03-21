package log

import (
	"MythicStone/global"
	"fmt"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"os"
	"time"
)

// LevelEncoderMapping holds the mapping between string values and zapcore.LevelEncoder functions.
var LevelEncoderMapping = map[string]zapcore.LevelEncoder{
	"capital":        zapcore.CapitalLevelEncoder,
	"lowercase":      zapcore.LowercaseLevelEncoder,
	"capitalColor":   zapcore.CapitalColorLevelEncoder,
	"lowercaseColor": zapcore.LowercaseColorLevelEncoder,
}
var encodeTimeMapping = map[string]func(time.Time, zapcore.PrimitiveArrayEncoder){
	"ISO8601":     zapcore.ISO8601TimeEncoder,
	"RFC3339":     zapcore.RFC3339TimeEncoder,
	"RFC3339Nano": zapcore.RFC3339NanoTimeEncoder,
}
var encodeDurationMapping = map[string]func(time.Duration, zapcore.PrimitiveArrayEncoder){
	"seconds": zapcore.SecondsDurationEncoder,
	"nanos":   zapcore.NanosDurationEncoder,
}
var encodeCallerMapping = map[string]func(zapcore.EntryCaller, zapcore.PrimitiveArrayEncoder){
	"short": zapcore.ShortCallerEncoder,
	"long":  zapcore.FullCallerEncoder,
}

// CustomLevelEncoder unmarshals a string to a zapcore.LevelEncoder.
func CustomLevelEncoder(name string) (zapcore.LevelEncoder, error) {
	if encoder, ok := LevelEncoderMapping[name]; ok {
		return encoder, nil
	}
	return nil, fmt.Errorf("unknown level encoder: %s", name)
}

func CustomTimeEncoder(name string) (func(time.Time, zapcore.PrimitiveArrayEncoder), error) {
	if encoder, ok := encodeTimeMapping[name]; ok {
		return encoder, nil
	}
	return nil, fmt.Errorf("unknown time encoder: %s", name)
}

func CustomDurationEncoder(name string) (func(time.Duration, zapcore.PrimitiveArrayEncoder), error) {
	if encoder, ok := encodeDurationMapping[name]; ok {
		return encoder, nil
	}
	return nil, fmt.Errorf("unknown duration encoder: %s", name)
}

func CustomCallerEncoder(name string) (func(zapcore.EntryCaller, zapcore.PrimitiveArrayEncoder), error) {
	if encoder, ok := encodeCallerMapping[name]; ok {
		return encoder, nil
	}
	return nil, fmt.Errorf("unknown caller encoder: %s", name)
}

// parseLevel converts a string level to a zapcore.Level
func parseLevel(level string) zapcore.Level {
	var l zapcore.Level
	if err := l.UnmarshalText([]byte(level)); err != nil {
		return zapcore.InfoLevel // default to Description if invalid level
	}
	return l
}



func load() (*zap.Config, error) {
	customCfg := global.Setting.Log

	if customCfg.Folder != "" {
		//folder exists
		folder := customCfg.Folder
		if err := os.MkdirAll(folder, os.ModePerm); err != nil {
			panic(err)
		}
	}

	levelEncoder, err := CustomLevelEncoder(customCfg.EncoderConfig.EncodeLevel)
	if err != nil {
		levelEncoder = zapcore.LowercaseLevelEncoder
	}
	timeEncoder, err := CustomTimeEncoder(customCfg.EncoderConfig.EncodeTime)
	if err != nil {
		timeEncoder = zapcore.ISO8601TimeEncoder
	}
	durationEncoder, err := CustomDurationEncoder(customCfg.EncoderConfig.EncodeDuration)
	if err != nil {
		durationEncoder = zapcore.SecondsDurationEncoder
	}
	callerEncoder, err := CustomCallerEncoder(customCfg.EncoderConfig.EncodeCaller)
	if err != nil {
		callerEncoder = zapcore.ShortCallerEncoder
	}

	zapCfg := zap.Config{
		Level:             zap.NewAtomicLevelAt(parseLevel(customCfg.Level)),
		Development:       customCfg.Development,
		DisableCaller:     customCfg.DisableCaller,
		DisableStacktrace: customCfg.DisableStacktrace,
		InitialFields:     customCfg.InitialFields,
		Encoding:          customCfg.Encoding,
		OutputPaths:       customCfg.OutputPaths,
		ErrorOutputPaths:  customCfg.ErrorOutputPaths,
		EncoderConfig: zapcore.EncoderConfig{
			MessageKey:     customCfg.EncoderConfig.MessageKey,
			LevelKey:       customCfg.EncoderConfig.LevelKey,
			TimeKey:        customCfg.EncoderConfig.TimeKey,
			NameKey:        customCfg.EncoderConfig.NameKey,
			CallerKey:      customCfg.EncoderConfig.CallerKey,
			FunctionKey:    customCfg.EncoderConfig.FunctionKey,
			StacktraceKey:  customCfg.EncoderConfig.StacktraceKey,
			SkipLineEnding: customCfg.EncoderConfig.SkipLineEnding,
			LineEnding:     customCfg.EncoderConfig.LineEnding + zapcore.DefaultLineEnding,
			EncodeLevel:    levelEncoder,
			EncodeTime:     timeEncoder,
			EncodeDuration: durationEncoder,
			EncodeCaller:   callerEncoder,

			// Add parsers for other encoders as needed
			ConsoleSeparator: customCfg.EncoderConfig.ConsoleSeparator,
		},
	}
	return &zapCfg, nil
}
