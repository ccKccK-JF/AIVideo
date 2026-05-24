package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	// instance 是全局共享的 Zap Logger（单例）。
	instance *zap.Logger
	// once 确保 Init 只会初始化一次，避免重复创建 Logger 导致日志配置不一致。
	once sync.Once
)

// Config 定义日志组件的初始化参数。
// 该项目使用 Zap 作为日志库，并通过 lumberjack 实现日志文件切割与压缩。
type Config struct {
	// ServiceName 服务名（建议用于区分不同微服务），当前版本主要用于外部调用方在日志字段中透传。
	ServiceName string
	// Level 日志级别：debug/info/warn/error。
	Level string
	// Filename 日志文件路径，例如 logs/gateway.log。
	Filename string
	// MaxSize 单个日志文件最大大小（MB），超过后会触发滚动。
	MaxSize int
	// MaxBackups 最多保留多少个历史日志文件。
	MaxBackups int
	// MaxAge 历史日志文件保留天数。
	MaxAge int
}

// Init 初始化全局 Logger（单例）。
// - 文件输出：使用 lumberjack 进行滚动切割与压缩；
// - 控制台输出：输出到 Stdout，便于本地开发和容器日志采集；
// - 编码格式：文件使用 JSON，控制台使用 ConsoleEncoder。
func Init(cfg *Config) {
	once.Do(func() {
		writer := &lumberjack.Logger{
			Filename:   cfg.Filename,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   true,
		}

		pe := zap.NewProductionEncoderConfig()
		pe.EncodeTime = zapcore.ISO8601TimeEncoder
		encoder := zapcore.NewJSONEncoder(pe)

		var level zapcore.Level
		switch cfg.Level {
		case "debug":
			level = zap.DebugLevel
		case "info":
			level = zap.InfoLevel
		case "warn":
			level = zap.WarnLevel
		case "error":
			level = zap.ErrorLevel
		default:
			level = zap.InfoLevel
		}

		core := zapcore.NewTee(
			zapcore.NewCore(encoder, zapcore.AddSync(writer), level),
			zapcore.NewCore(zapcore.NewConsoleEncoder(pe), zapcore.AddSync(os.Stdout), level),
		)

		instance = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	})
}

// L 获取全局 Logger 实例。
// 如果 Init 未被调用，则会创建一个默认的 Production Logger 作为兜底，避免空指针。
func L() *zap.Logger {
	if instance == nil {
		instance, _ = zap.NewProduction()
	}
	return instance
}

// WithTraceID 为 Logger 注入 trace_id 字段，便于链路追踪（例如在网关层生成并在下游透传）。
func WithTraceID(traceID string) *zap.Logger {
	return L().With(zap.String("trace_id", traceID))
}
