package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.SugaredLogger
}

var (
	log *Logger
)

// Config 日志配置
type Config struct {
	Level      string // debug, info, warn, error
	OutputPath string // 日志文件路径，空则只输出到控制台
	JSONFormat bool   // 是否使用JSON格式
}

func defaultConfig() Config {
	return Config{
		Level:      "info",
		OutputPath: "",
		JSONFormat: true,
	}
}

// Init 初始化日志系统
func Init(cfg ...Config) error {
	config := defaultConfig()
	if len(cfg) > 0 {
		config = cfg[0]
	}

	// 解析日志级别
	level := zapcore.InfoLevel
	if err := level.UnmarshalText([]byte(config.Level)); err != nil {
		level = zapcore.InfoLevel
	}

	// 编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	// 创建编码器
	cores := []zapcore.Core{}

	// 控制台输出
	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)
	cores = append(cores, zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), level))

	// 文件输出
	if config.OutputPath != "" {
		fileEncoder := zapcore.NewJSONEncoder(encoderConfig)
		fileWriter, err := os.OpenFile(config.OutputPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		cores = append(cores, zapcore.NewCore(fileEncoder, zapcore.AddSync(fileWriter), level))
	}

	// 创建zap logger
	core := zapcore.NewTee(cores...)
	zapLogger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))

	log = &Logger{
		SugaredLogger: zapLogger.Sugar(),
	}

	return nil
}

// GetLogger 获取日志实例
func GetLogger() *Logger {
	if log == nil {
		// 如果未初始化，使用默认配置
		_ = Init()
	}
	return log
}

// Debug 调试级别日志
func (l *Logger) Debug(args ...interface{}) {
	l.SugaredLogger.Debug(args...)
}

// Debugf 格式化调试级别日志
func (l *Logger) Debugf(template string, args ...interface{}) {
	l.SugaredLogger.Debugf(template, args...)
}

// Info 信息级别日志
func (l *Logger) Info(args ...interface{}) {
	l.SugaredLogger.Info(args...)
}

// Infof 格式化信息级别日志
func (l *Logger) Infof(template string, args ...interface{}) {
	l.SugaredLogger.Infof(template, args...)
}

// Warn 警告级别日志
func (l *Logger) Warn(args ...interface{}) {
	l.SugaredLogger.Warn(args...)
}

// Warnf 格式化警告级别日志
func (l *Logger) Warnf(template string, args ...interface{}) {
	l.SugaredLogger.Warnf(template, args...)
}

// Error 错误级别日志
func (l *Logger) Error(args ...interface{}) {
	l.SugaredLogger.Error(args...)
}

// Errorf 格式化错误级别日志
func (l *Logger) Errorf(template string, args ...interface{}) {
	l.SugaredLogger.Errorf(template, args...)
}

// Sync 刷新缓冲区
func (l *Logger) Sync() {
	_ = l.SugaredLogger.Sync()
}

// 全局便捷方法
func Debug(args ...interface{}) {
	GetLogger().Debug(args...)
}

func Debugf(template string, args ...interface{}) {
	GetLogger().Debugf(template, args...)
}

func Info(args ...interface{}) {
	GetLogger().Info(args...)
}

func Infof(template string, args ...interface{}) {
	GetLogger().Infof(template, args...)
}

func Warn(args ...interface{}) {
	GetLogger().Warn(args...)
}

func Warnf(template string, args ...interface{}) {
	GetLogger().Warnf(template, args...)
}

func Error(args ...interface{}) {
	GetLogger().Error(args...)
}

func Errorf(template string, args ...interface{}) {
	GetLogger().Errorf(template, args...)
}

func Sync() {
	GetLogger().Sync()
}
