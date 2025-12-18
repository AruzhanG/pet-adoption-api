package logger

import "go.uber.org/zap"

var Log *zap.Logger

func Init() {
	// Production config: JSON logs, timestamps, level, etc.
	Log, _ = zap.NewProduction()
}

func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
