package utils

import (
	"drone-forum/config"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	Log    *zap.Logger // 全局普通日志
	ErrLog *zap.Logger // 错误日志单独存储
)

// InitLogger 初始化zap日志
func InitLogger(cfg *config.LogConfig) {
	// 创建日志目录
	if err := os.MkdirAll(cfg.Path, os.ModePerm); err != nil {
		panic("创建日志目录失败: " + err.Error())
	}

	// 日志级别
	level := zap.InfoLevel
	switch cfg.Level {
	case "debug":
		level = zap.DebugLevel
	case "info":
		level = zap.InfoLevel
	case "warn":
		level = zap.WarnLevel
	case "error":
		level = zap.ErrorLevel
	}

	// 编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 普通日志写入器（按天分割）
	infoWriter := &lumberjack.Logger{
		Filename:   filepath.Join(cfg.Path, "app.log"),
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   true,
	}

	// 错误日志写入器（单独存储）
	errorWriter := &lumberjack.Logger{
		Filename:   filepath.Join(cfg.Path, "error.log"),
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   true,
	}

	// 同时输出到控制台和文件
	infoCore := zapcore.NewTee(
		zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(infoWriter),
			level,
		),
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			level,
		),
	)

	errorCore := zapcore.NewTee(
		zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(errorWriter),
			zap.ErrorLevel,
		),
	)

	Log = zap.New(infoCore, zap.AddCaller(), zap.AddCallerSkip(0))
	ErrLog = zap.New(errorCore, zap.AddCaller())

	zap.ReplaceGlobals(Log)
	Log.Info("日志初始化完成")
}

// GetTodayLogFileName 获取当天日志文件名
func GetTodayLogFileName() string {
	return time.Now().Format("2006-01-02") + ".log"
}
