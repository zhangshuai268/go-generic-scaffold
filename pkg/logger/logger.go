package logger

import (
	"fmt"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Logger 日志封装
type Logger struct {
	zap *zap.SugaredLogger
}

// New 创建日志实例
func New(level, filePath string, maxSize, maxAge, maxBackups int) (*Logger, error) {
	zapLevel := parseLevel(level)

	var core zapcore.Core
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "time"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	if filePath != "" {
		// 文件输出
		fileWriter := &lumberjack.Logger{
			Filename:   filePath,
			MaxSize:    maxSize,
			MaxAge:     maxAge,
			MaxBackups: maxBackups,
			Compress:   true,
		}
		fileCore := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(fileWriter),
			zapLevel,
		)
		// 同时输出到控制台
		consoleCore := zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			zapLevel,
		)
		core = zapcore.NewTee(fileCore, consoleCore)
	} else {
		// 仅控制台输出
		core = zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			zapLevel,
		)
	}

	zapLogger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	return &Logger{zap: zapLogger.Sugar()}, nil
}

// Debug 调试日志
func (l *Logger) Debug(format string, args ...interface{}) {
	l.zap.Debugf(format, args...)
}

// Info 信息日志
func (l *Logger) Info(format string, args ...interface{}) {
	l.zap.Infof(format, args...)
}

// Warn 警告日志
func (l *Logger) Warn(format string, args ...interface{}) {
	l.zap.Warnf(format, args...)
}

// Error 错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	l.zap.Errorf(format, args...)
}

// Fatal 致命错误日志
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.zap.Fatalf(format, args...)
	os.Exit(1)
}

// Sync 刷新日志缓冲
func (l *Logger) Sync() {
	_ = l.zap.Sync()
}

// WithFields 带字段的日志
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	args := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	return &Logger{zap: l.zap.With(args...)}
}

func parseLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		fmt.Printf("Unknown log level '%s', defaulting to 'info'\n", level)
		return zapcore.InfoLevel
	}
}
