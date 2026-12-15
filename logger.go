package main

import (
	"os"
	"path/filepath"

	"pirate-wars/cmd/common"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// A desktop launch can start in a read-only directory. Logging is optional.
func logOutput() *os.File {
	if cache, err := os.UserCacheDir(); err == nil {
		dir := filepath.Join(cache, "pirate-wars")
		if os.MkdirAll(dir, 0700) == nil {
			if f, err := os.OpenFile(filepath.Join(dir, common.LogFile), os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0600); err == nil {
				return f
			}
		}
	}
	return os.Stderr
}

func createLogger() (*zap.SugaredLogger, func()) {
	output := logOutput()
	enc := zap.NewProductionEncoderConfig()
	enc.EncodeTime = zapcore.ISO8601TimeEncoder
	core := zapcore.NewCore(zapcore.NewConsoleEncoder(enc), zapcore.Lock(output), BASE_LOG_LEVEL)
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))
	if DEV_MODE {
		logger = logger.WithOptions(zap.Development())
	}
	return logger.Sugar(), func() {
		_ = logger.Sync()
		if output != os.Stderr {
			_ = output.Close()
		}
	}
}
