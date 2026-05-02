package infrastructure

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// LogLevel 日志级别
type LogLevel string

const (
	LogLevelDebug   LogLevel = "debug"
	LogLevelInfo    LogLevel = "info"
	LogLevelWarn    LogLevel = "warn"
	LogLevelError   LogLevel = "error"
	LogLevelFatal   LogLevel = "fatal"
	LogLevelPanic   LogLevel = "panic"
)

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level           LogLevel `json:"level"`
	Output          string   `json:"output"`
	File            string   `json:"file"`
	MaxFileSize     int      `json:"max_file_size"`
	MaxBackups      int      `json:"max_backups"`
	MaxAge          int      `json:"max_age"`
	Compress        bool     `json:"compress"`
	IncludeCaller   bool     `json:"include_caller"`
	IncludeTimestamp bool    `json:"include_timestamp"`
	JSONFormat      bool     `json:"json_format"`
}

// Logger 日志管理结构
type Logger struct {
	logger    *zerolog.Logger
	config    LoggerConfig
	writers   []io.Writer
	mu        sync.RWMutex
	level     zerolog.Level
}

// NewLoggerFromConfig 从配置创建日志管理实例
func NewLoggerFromConfig(config *Config) *Logger {
	loggerConfig := loadLoggerConfig(config)
	return NewLoggerWithConfig(loggerConfig)
}

// loadLoggerConfig 加载日志配置
func loadLoggerConfig(config *Config) LoggerConfig {
	return LoggerConfig{
		Level:           LogLevel(config.GetString("logging.level")),
		File:            config.GetString("logging.file"),
		MaxFileSize:     config.GetInt("logging.max_size"),
		MaxBackups:      config.GetInt("logging.max_backups"),
		MaxAge:          config.GetInt("logging.max_age"),
		Compress:        false,
		IncludeCaller:   true,
		IncludeTimestamp: true,
		JSONFormat:      false,
	}
}

// NewLogger 创建日志管理实例
func NewLogger() *Logger {
	return NewLoggerWithConfig(LoggerConfig{
		Level:           LogLevelInfo,
		Output:          "console",
		IncludeCaller:   true,
		IncludeTimestamp: true,
		JSONFormat:      false,
	})
}

// NewLoggerWithConfig 根据配置创建日志管理实例
func NewLoggerWithConfig(config LoggerConfig) *Logger {
	writers := make([]io.Writer, 0)

	// 添加控制台输出
	if config.Output == "console" || config.Output == "both" {
		consoleWriter := zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
		writers = append(writers, consoleWriter)
	}

	// 添加文件输出
	if config.File != "" {
		fileWriter, err := createFileWriter(config)
		if err == nil {
			writers = append(writers, fileWriter)
		}
	}

	// 创建多输出写入器
	multiWriter := io.MultiWriter(writers...)

	// 设置日志级别
	level := getZerologLevel(config.Level)

	// 创建基础日志记录器
	baseLogger := zerolog.New(multiWriter).Level(level)

	// 添加时间戳
	if config.IncludeTimestamp {
		baseLogger = baseLogger.With().Timestamp().Logger()
	}

	// 添加调用者信息
	if config.IncludeCaller {
		baseLogger = baseLogger.With().Caller().Logger()
	}

	return &Logger{
		logger:  &baseLogger,
		config:  config,
		writers: writers,
		level:   level,
	}
}

// createFileWriter 创建文件写入器
func createFileWriter(config LoggerConfig) (io.Writer, error) {
	// 确保目录存在
	dir := filepath.Dir(config.File)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// 创建文件
	file, err := os.OpenFile(config.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	return file, nil
}

// getZerologLevel 将 LogLevel 转换为 zerolog.Level
func getZerologLevel(level LogLevel) zerolog.Level {
	switch level {
	case LogLevelDebug:
		return zerolog.DebugLevel
	case LogLevelInfo:
		return zerolog.InfoLevel
	case LogLevelWarn:
		return zerolog.WarnLevel
	case LogLevelError:
		return zerolog.ErrorLevel
	case LogLevelFatal:
		return zerolog.FatalLevel
	case LogLevelPanic:
		return zerolog.PanicLevel
	default:
		return zerolog.InfoLevel
	}
}

// WithFields 添加字段到日志
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	logger := *l.logger
	for key, value := range fields {
		logger = logger.With().Interface(key, value).Logger()
	}

	return &Logger{
		logger:  &logger,
		config:  l.config,
		writers: l.writers,
		level:   l.level,
	}
}

// WithField 添加单个字段到日志
func (l *Logger) WithField(key string, value interface{}) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	logger := l.logger.With().Interface(key, value).Logger()

	return &Logger{
		logger:  &logger,
		config:  l.config,
		writers: l.writers,
		level:   l.level,
	}
}

// WithError 添加错误到日志
func (l *Logger) WithError(err error) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	logger := l.logger.With().Err(err).Logger()

	return &Logger{
		logger:  &logger,
		config:  l.config,
		writers: l.writers,
		level:   l.level,
	}
}

// WithCaller 添加调用者信息到日志
func (l *Logger) WithCaller() *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	// 获取调用者信息
	pc, file, line, ok := runtime.Caller(1)
	if !ok {
		return l
	}

	funcName := runtime.FuncForPC(pc).Name()
	funcName = filepath.Base(funcName)

	logger := l.logger.With().
		Str("caller", fmt.Sprintf("%s:%d:%s", filepath.Base(file), line, funcName)).
		Logger()

	return &Logger{
		logger:  &logger,
		config:  l.config,
		writers: l.writers,
		level:   l.level,
	}
}

// Info 记录信息日志
func (l *Logger) Info(message string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	l.logger.Info().Msgf(message, args...)
}

// Error 记录错误日志
func (l *Logger) Error(message string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	l.logger.Error().Msgf(message, args...)
}

// Warn 记录警告日志
func (l *Logger) Warn(message string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	l.logger.Warn().Msgf(message, args...)
}

// Debug 记录调试日志
func (l *Logger) Debug(message string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	l.logger.Debug().Msgf(message, args...)
}

// Fatal 记录致命错误日志并退出
func (l *Logger) Fatal(message string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	l.logger.Fatal().Msgf(message, args...)
}

// Panic 记录恐慌日志并触发 panic
func (l *Logger) Panic(message string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	l.logger.Panic().Msgf(message, args...)
}

// Trace 记录跟踪日志
func (l *Logger) Trace(message string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	l.logger.Trace().Msgf(message, args...)
}

// SetLevel 设置日志级别
func (l *Logger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.config.Level = level
	l.level = getZerologLevel(level)

	// 重新创建日志记录器
	baseLogger := zerolog.New(io.MultiWriter(l.writers...)).Level(l.level)
	if l.config.IncludeTimestamp {
		baseLogger = baseLogger.With().Timestamp().Logger()
	}
	if l.config.IncludeCaller {
		baseLogger = baseLogger.With().Caller().Logger()
	}
	l.logger = &baseLogger
}

// GetLevel 获取当前日志级别
func (l *Logger) GetLevel() LogLevel {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.config.Level
}

// IsDebugEnabled 检查调试级别是否启用
func (l *Logger) IsDebugEnabled() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.level <= zerolog.DebugLevel
}

// IsInfoEnabled 检查信息级别是否启用
func (l *Logger) IsInfoEnabled() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.level <= zerolog.InfoLevel
}

// IsWarnEnabled 检查警告级别是否启用
func (l *Logger) IsWarnEnabled() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.level <= zerolog.WarnLevel
}

// IsErrorEnabled 检查错误级别是否启用
func (l *Logger) IsErrorEnabled() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.level <= zerolog.ErrorLevel
}

// Close 关闭日志写入器
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, writer := range l.writers {
		if closer, ok := writer.(io.Closer); ok {
			if err := closer.Close(); err != nil {
				return err
			}
		}
	}

	return nil
}

// Named 创建命名日志记录器
func (l *Logger) Named(name string) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	logger := l.logger.With().Str("name", name).Logger()

	return &Logger{
		logger:  &logger,
		config:  l.config,
		writers: l.writers,
		level:   l.level,
	}
}

// WithService 添加服务名称到日志
func (l *Logger) WithService(service string) *Logger {
	return l.WithField("service", service)
}

// WithRequestID 添加请求 ID 到日志
func (l *Logger) WithRequestID(requestID string) *Logger {
	return l.WithField("request_id", requestID)
}

// WithUser 添加用户信息到日志
func (l *Logger) WithUser(user string) *Logger {
	return l.WithField("user", user)
}

// WithOperation 添加操作信息到日志
func (l *Logger) WithOperation(operation string) *Logger {
	return l.WithField("operation", operation)
}

// WithDuration 添加执行时间到日志
func (l *Logger) WithDuration(duration time.Duration) *Logger {
	return l.WithField("duration", duration)
}

// WithStatus 添加状态信息到日志
func (l *Logger) WithStatus(status string) *Logger {
	return l.WithField("status", status)
}

// WithMetadata 添加元数据到日志
func (l *Logger) WithMetadata(metadata map[string]interface{}) *Logger {
	return l.WithFields(metadata)
}

// Log 记录指定级别的日志
func (l *Logger) Log(level LogLevel, message string, args ...interface{}) {
	switch level {
	case LogLevelDebug:
		l.Debug(message, args...)
	case LogLevelInfo:
		l.Info(message, args...)
	case LogLevelWarn:
		l.Warn(message, args...)
	case LogLevelError:
		l.Error(message, args...)
	case LogLevelFatal:
		l.Fatal(message, args...)
	case LogLevelPanic:
		l.Panic(message, args...)
	default:
		l.Info(message, args...)
	}
}
