package logger

import (
	"path/filepath"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type LoggerConfig struct {
	Name  string `mapstructure:"name"`
	Level int    `mapstructure:"level"`
}

type Options struct {
	Path       string `mapstructure:"path"`
	MaxSize    int    `mapstructure:"maxSize"`
	MaxBackups int    `mapstructure:"maxBackups"`
	MaxAge     int    `mapstructure:"maxAge"`
	Compress   bool   `mapstructure:"compress"`
	Console    bool   `mapstructure:"console"`
}

type Logger struct {
	loggers map[string]*zap.Logger
}

var (
	instance *Logger
	once     sync.Once
)

func Init(configs []LoggerConfig, options Options) {
	once.Do(func() {
		instance = NewLogger(configs, options)
	})
}

func GetLogger() *Logger {
	if instance == nil {
		return &Logger{loggers: map[string]*zap.Logger{}}
	}
	return instance
}

func L(name string) *zap.Logger {
	return GetLogger().GetLogger(name)
}

func NewLogger(configs []LoggerConfig, options Options) *Logger {
	logger := &Logger{
		loggers: make(map[string]*zap.Logger),
	}

	for _, config := range configs {
		writer := &lumberjack.Logger{
			Filename: filepath.Join(options.Path, config.Name+".log"),
			// Filename:   "test.log",
			MaxSize:    options.MaxSize,
			MaxBackups: options.MaxBackups,
			MaxAge:     options.MaxAge,
			Compress:   options.Compress,
		}

		core := zapcore.NewCore(
			zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
			zapcore.AddSync(writer),
			zap.LevelEnablerFunc(func(level zapcore.Level) bool {
				return level >= zapcore.Level(config.Level)
			}),
		)

		logger.loggers[config.Name] = zap.New(core)
	}

	return logger
}

func (l *Logger) GetLogger(name string) *zap.Logger {
	return l.loggers[name]
}
