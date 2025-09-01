package logger

import "go.uber.org/zap"

func SetupLogger() *zap.Logger {
	logr, err := zap.NewDevelopment()
	if err != nil {
		panic("failed to initialize zap logger: " + err.Error())
	}
	return logr
}
