// Package logger 提供基于 zap 的日志初始化。
package logger

import (
    "socialcontact/internal/conf"
    "os"

    "github.com/google/wire"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

// ProviderSet 是日志组件依赖提供者集合。
var ProviderSet = wire.NewSet(NewLogger)

// NewLogger 根据配置创建 zap.Logger。
func NewLogger(c *conf.Log) (*zap.Logger, error) {
    encoderConfig := zap.NewProductionEncoderConfig()
    encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	var encoder zapcore.Encoder
	if c.Encoding == "console" {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	level, err := zapcore.ParseLevel(c.Level)
	if err != nil {
		level = zapcore.InfoLevel
	}

	core := zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), level)
	return zap.New(core), nil
}
