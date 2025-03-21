package logConfig

import "go.uber.org/zap/zapcore"

// CustomZapConfig represents the YAML configuration structure for zap
type CustomZapConfig struct {
	Folder string `json:"folder" yaml:"folder"`
	// Level is the minimum enabled logging level. Note that this is a dynamic
	// level, so calling Config.Level.SetLevel will atomically change the log
	// level of all loggers descended from this config.
	Level string `json:"level" yaml:"level"`
	// Development puts the logger in development mode, which changes the
	// behavior of DPanicLevel and takes stacktraces more liberally.
	Development bool `json:"development" yaml:"development"`
	// DisableCaller stops annotating logs with the calling function's file
	// name and line number. By default, all logs are annotated.
	DisableCaller bool `json:"disableCaller" yaml:"disableCaller"`
	// DisableStacktrace completely disables automatic stacktrace capturing. By
	// default, stacktraces are captured for WarnLevel and above logs in
	// development and ErrorLevel and above in production.
	DisableStacktrace bool `json:"disableStacktrace" yaml:"disableStacktrace"`
	// Encoding sets the logger's encoding. Valid values are "json" and
	// "console", as well as any third-party encodings registered via
	// RegisterEncoder.
	Encoding string `json:"encoding" yaml:"encoding"`
	// EncoderConfig sets options for the chosen encoder. See
	// zapcore.EncoderConfig for details.
	EncoderConfig EncoderConfig `json:"encoderConfig" yaml:"encoderConfig"`
	// OutputPaths is a list of URLs or file paths to write logging output to.
	// See Open for details.
	OutputPaths []string `json:"outputPaths" yaml:"outputPaths"`
	// ErrorOutputPaths is a list of URLs to write internal logger errors to.
	// The default is standard error.
	//
	// Note that this setting only affects internal errors; for sample code that
	// sends error-level logs to a different location from info- and debug-level
	// logs, see the package-level AdvancedConfiguration example.
	ErrorOutputPaths []string `json:"errorOutputPaths" yaml:"errorOutputPaths"`
	// InitialFields is a collection of fields to add to the root logger.
	InitialFields map[string]interface{} `json:"initialFields" yaml:"initialFields"`
}

// EncoderConfig allows users to configure the concrete encoders supplied by zapcore.
type EncoderConfig struct {
	MessageKey       string `yaml:"messageKey"`
	LevelKey         string `yaml:"levelKey"`
	TimeKey          string `yaml:"timeKey"`
	NameKey          string `yaml:"nameKey"`
	CallerKey        string `yaml:"callerKey"`
	FunctionKey      string `yaml:"functionKey"`
	StacktraceKey    string `yaml:"stacktraceKey"`
	SkipLineEnding   bool   `yaml:"skipLineEnding"`
	LineEnding       string `yaml:"lineEnding"`
	EncodeLevel      string `yaml:"levelEncoder"`
	EncodeTime       string `yaml:"timeEncoder"`
	EncodeDuration   string `yaml:"durationEncoder"`
	EncodeCaller     string `yaml:"callerEncoder"`
	ConsoleSeparator string `yaml:"consoleSeparator"`

	//EncodeName       string `yaml:"nameEncoder"`
}

func DefaultZapConfig() CustomZapConfig {
	return CustomZapConfig{
		Folder:            "logs",
		Level:             "debug",
		Development:       false,
		DisableCaller:     false,
		DisableStacktrace: false,
		InitialFields:     nil,
		Encoding:          "json",
		OutputPaths:       []string{"stdout"},
		ErrorOutputPaths:  []string{"stderr"},
		EncoderConfig: EncoderConfig{
			MessageKey:       "msg",
			LevelKey:         "level",
			TimeKey:          "time",
			NameKey:          "logger",
			CallerKey:        "caller",
			FunctionKey:      zapcore.OmitKey,
			StacktraceKey:    "stacktrace",
			SkipLineEnding:   false,
			LineEnding:       "",
			EncodeLevel:      "lowercaseColor",
			EncodeTime:       "ISO8601",
			EncodeDuration:   "seconds",
			EncodeCaller:     "short",
			ConsoleSeparator: "",
		},
	}
}
