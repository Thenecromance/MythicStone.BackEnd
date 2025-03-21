package log

func Debug(args ...interface{}) {

	Instance._logger.Debug(args...)
}

func Debugw(msg string, keysAndValues ...interface{}) {
	Instance._logger.Debugw(msg, keysAndValues...)
}

func Debugf(template string, args ...interface{}) {

	Instance._logger.Debugf(template, args...)
}

func Debugln(args ...interface{}) {
	Instance._logger.Debugln(args...)
}

func Info(args ...interface{}) {
	Instance._logger.Info(args...)
}

func Infow(msg string, keysAndValues ...interface{}) {
	Instance._logger.Infow(msg, keysAndValues...)
}

func Infof(template string, args ...interface{}) {
	Instance._logger.Infof(template, args...)
}

func Infoln(args ...interface{}) {
	Instance._logger.Infoln(args...)
}

func Warn(args ...interface{}) {
	Instance._logger.Warn(args...)
}

func Warnw(msg string, keysAndValues ...interface{}) {
	Instance._logger.Warnw(msg, keysAndValues...)
}

func Warnf(template string, args ...interface{}) {
	Instance._logger.Warnf(template, args...)
}

func Warnln(args ...interface{}) {
	Instance._logger.Warnln(args...)
}

func Error(args ...interface{}) {
	Instance._logger.Error(args...)
}

func Errorw(msg string, keysAndValues ...interface{}) {
	Instance._logger.Errorw(msg, keysAndValues...)
}

func Errorf(template string, args ...interface{}) {
	Instance._logger.Errorf(template, args...)
}

func Errorln(args ...interface{}) {
	Instance._logger.Errorln(args...)

}

func Fatal(args ...interface{}) {
	Instance._logger.Fatal(args...)
}

func Fatalw(msg string, keysAndValues ...interface{}) {
	Instance._logger.Fatalw(msg, keysAndValues...)
}

func Fatalf(template string, args ...interface{}) {
	Instance._logger.Fatalf(template, args...)
}

func Fatalln(args ...interface{}) {
	Instance._logger.Fatalln(args...)
}

func DPanic(args ...interface{}) {
	Instance._logger.DPanic(args...)
}

func DPanicw(msg string, keysAndValues ...interface{}) {
	Instance._logger.DPanicw(msg, keysAndValues...)
}

func DPanicf(template string, args ...interface{}) {
	Instance._logger.DPanicf(template, args...)
}

func DPanicln(args ...interface{}) {
	Instance._logger.DPanicln(args...)
}
