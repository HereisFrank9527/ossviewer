package logger

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger 日志管理器
type Logger struct {
	logger     *zap.Logger
	sugar      *zap.SugaredLogger
	config     *Config
	once       sync.Once
}

// Config 日志配置
type Config struct {
	Level       string `json:"level"`
	Format      string `json:"format"`
	OutputFile  string `json:"output_file"`
	EnableConsole bool `json:"enable_console"`
}

// NewLogger 创建新的日志实例
func NewLogger(config ...*Config) *Logger {
	l := &Logger{}

	// 使用默认配置或传入的配置
	cfg := getDefaultConfig()
	if len(config) > 0 && config[0] != nil {
		cfg = config[0]
	}
	l.config = cfg

	// 初始化日志
	l.init()

	return l
}

// init 初始化日志配置
func (l *Logger) init() {
	l.once.Do(func() {
		// 解析日志级别
		level := l.parseLevel(l.config.Level)

		// 创建编码器
		encoder := l.createEncoder()

		// 创建核心
		core := l.createCore(encoder, level)

		// 构建日志记录器
		l.logger = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))
		l.sugar = l.logger.Sugar()

		// 记录启动信息
		l.logger.Info("Logger initialized",
			"level", l.config.Level,
			"format", l.config.Format,
			"output_file", l.config.OutputFile,
			"enable_console", l.config.EnableConsole,
		)
	})
}

// Debug 调试日志
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.sugar.Debugw(msg, args...)
}

// Info 信息日志
func (l *Logger) Info(msg string, args ...interface{}) {
	l.sugar.Infow(msg, args...)
}

// Warn 警告日志
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.sugar.Warnw(msg, args...)
}

// Error 错误日志
func (l *Logger) Error(msg string, args ...interface{}) {
	l.sugar.Errorw(msg, args...)
}

// Fatal 致命错误日志
func (l *Logger) Fatal(msg string, args ...interface{}) {
	l.sugar.Fatalw(msg, args...)
}

// WithFields 添加上下文字段
func (l *Logger) WithFields(fields map[string]interface{}) *zap.SugaredLogger {
	return l.sugar.With(l.sugar.FromReflect())
}

// GetZapLogger 获取原始 zap logger
func (l *Logger) GetZapLogger() *zap.Logger {
	return l.logger
}

// parseLevel 解析日志级别
func (l *Logger) parseLevel(levelStr string) zapcore.Level {
	switch strings.ToLower(levelStr) {
	case "debug":
		return zap.DebugLevel
	case "info":
		return zap.InfoLevel
	case "warn", "warning":
		return zap.WarnLevel
	case "error":
		return zap.ErrorLevel
	case "fatal":
		return zap.FatalLevel
	default:
		return zap.InfoLevel
	}
}

// createEncoder 创建编码器
func (l *Logger) createEncoder() zapcore.Encoder {
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.LevelKey = "level"
	encoderConfig.NameKey = "logger"
	encoderConfig.CallerKey = "caller"
	encoderConfig.FunctionKey = "function"
	encoderConfig.MessageKey = "message"
	encoderConfig.StacktraceKey = "stacktrace"
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	if l.config.Format == "json" {
		return zapcore.NewJSONEncoder(encoderConfig)
	}

	return zapcore.NewConsoleEncoder(encoderConfig)
}

// createCore 创建日志核心
func (l *Logger) createCore(encoder zapcore.Encoder, level zapcore.Level) zapcore.Core {
	cores := make([]zapcore.Core, 0)

	// 控制台输出
	if l.config.EnableConsole {
		consoleWriter := zapcore.Lock(os.Stdout)
		consoleCore := zapcore.NewCore(encoder, consoleWriter, level)
		cores = append(cores, consoleCore)
	}

	// 文件输出
	if l.config.OutputFile != "" {
		// 确保日志目录存在
		logDir := filepath.Dir(l.config.OutputFile)
		if err := os.MkdirAll(logDir, 0755); err == nil {
			// 创建文件写入器
			fileWriter, err := os.OpenFile(l.config.OutputFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
			if err == nil {
				fileCore := zapcore.NewCore(encoder, zapcore.Lock(fileWriter), level)
				cores = append(cores, fileCore)
			}
		}
	}

	// 如果没有有效的核心，创建一个默认的
	if len(cores) == 0 {
		nullWriter := zapcore.AddSync(io.Discard)
		cores = append(cores, zapcore.NewCore(encoder, nullWriter, level))
	}

	return zapcore.NewTee(cores...)
}

// getDefaultConfig 获取默认配置
func getDefaultConfig() *Config {
	return &Config{
		Level:         "info",
		Format:        "json",
		OutputFile:    "logs/ossviewer.log",
		EnableConsole: true,
	}
}

// SetLevel 动态设置日志级别
func (l *Logger) SetLevel(level string) {
	l.config.Level = level
	l.init() // 重新初始化以应用新级别
}

// SetOutputFile 动态设置输出文件
func (l *Logger) SetOutputFile(outputFile string) {
	l.config.OutputFile = outputFile
	l.init() // 重新初始化以应用新输出
}

// SetEnableConsole 动态设置是否启用控制台输出
func (l *Logger) SetEnableConsole(enableConsole bool) {
	l.config.EnableConsole = enableConsole
	l.init() // 重新初始化以应用新配置
}