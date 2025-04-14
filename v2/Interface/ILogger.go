package Interface

type ILogger interface {
	// Debugf logs a formatted debug message.
	Debugf(format string, args ...interface{})
	// Infof logs a formatted info message.
	Infof(format string, args ...interface{})
	// Warnf logs a formatted warning message.
	Warnf(format string, args ...interface{})
	// Errorf logs a formatted error message.
	Errorf(format string, args ...interface{})
	// Fatalf logs a formatted fatal message and exits the application.
	Fatalf(format string, args ...interface{})
	// Panicf logs a formatted panic message and panics.
	Panicf(format string, args ...interface{})
	// Debug logs a debug message.
	Debug(args ...interface{})
	// Info logs an info message.
	Info(args ...interface{})
	// Warn logs a warning message.
	Warn(args ...interface{})
	// Error logs an error message.
	Error(args ...interface{})
	// Fatal logs a fatal message and exits the application.
	Fatal(args ...interface{})
	// Panic logs a panic message and panics.
	Panic(args ...interface{})
}
