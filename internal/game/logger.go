package game

import (
	"io"
	"os"
	"path/filepath"

	"pirate-wars/internal/common"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Normal play writes nothing. Use -log=debug while developing.
const defaultLogLevel = zapcore.WarnLevel

// A desktop launch can start in a read-only directory. Logging is optional.
// The browser has no cache directory, so its warnings reach the console.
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

func newLogger(w io.Writer, level zapcore.Level) *zap.SugaredLogger {
	enc := zap.NewProductionEncoderConfig()
	enc.EncodeTime = zapcore.ISO8601TimeEncoder
	core := zapcore.NewCore(zapcore.NewConsoleEncoder(enc), zapcore.Lock(zapcore.AddSync(w)), level)
	return zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel)).Sugar()
}

func createLogger(level zapcore.Level) (*zap.SugaredLogger, func()) {
	output := logOutput()
	logger := newLogger(output, level)
	return logger, func() {
		_ = logger.Sync()
		if output != os.Stderr {
			_ = output.Close()
		}
	}
}
