package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/Guiii-lz/company-crud-go-mongo/internal/config"
)

func New(cfg *config.Config) *zap.Logger {
	level := zapcore.InfoLevel
	if cfg.LogLevel == "debug" {
		level = zapcore.DebugLevel
	}
	cfgZap := zap.NewProductionConfig()
	cfgZap.Level = zap.NewAtomicLevelAt(level)
	logger, _ := cfgZap.Build()
	return logger
}
