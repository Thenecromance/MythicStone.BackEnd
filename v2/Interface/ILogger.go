package Interface

type ILogger interface {
	// Debugf logs a debug message
	Debugf(format string, args ...interface{})

	// Infof logs an info message
	Infof(format string, args ...interface{})

	// Warnf logs a warning message
	Warnf(format string, args ...interface{})

	// Errorf logs an error message
	Errorf(format string, args ...interface{})

	// Fatalf logs a fatal message
	Fatalf(format string, args ...interface{})

	// Panicf logs a panic message
	Panicf(format string, args ...interface{})

	// Debug logs a debug message
	Debug(args ...interface{})
	// Info logs an info message
	Info(args ...interface{})
	// Warn logs a warning message
	Warn(args ...interface{})
	// Error logs an error message
	Error(args ...interface{})
	// Fatal logs a fatal message
	Fatal(args ...interface{})
	// Panic logs a panic message
	Panic(args ...interface{})
}
