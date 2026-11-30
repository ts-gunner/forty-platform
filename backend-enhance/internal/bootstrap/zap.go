package bootstrap

import (
	"fmt"
	"github.com/ts-gunner/forty-platform/internal/pkg"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"os"
	"time"
)

type CustomZapCore struct {
	config *AppConfig
	level  zapcore.Level
	zapcore.Core
}

// 初始化日志模块
func InitZapLogger(cfg *AppConfig) (logger *zap.Logger) {
	if ok, _ := pkg.FolderPathExists(cfg.Zap.Director); !ok {
		fmt.Printf("创建日志文件夹 --> %s\n", cfg.Zap.Director)
		_ = os.Mkdir(cfg.Zap.Director, os.ModePerm)
	}
	level, err := zapcore.ParseLevel(cfg.Zap.Level)
	if err != nil {
		level = zapcore.InfoLevel
	}
	logger = zap.New(NewZapCore(cfg, level))

	if cfg.Zap.ShowLine {
		logger = logger.WithOptions(zap.AddCaller())
	}
	return logger
}

func NewZapCore(cfg *AppConfig, level zapcore.Level) *CustomZapCore {
	entity := &CustomZapCore{config: cfg, level: level}
	syncer := entity.WriteSyncer()
	// 过滤掉小于level等级的日志
	levelEnabler := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
		return l >= level
	})
	entity.Core = zapcore.NewCore(cfg.Zap.Encoder(), syncer, levelEnabler)
	return entity
}

func (c *CustomZapCore) WriteSyncer() zapcore.WriteSyncer {
	cutter := NewCutter(
		c.config.Zap.Director,
		c.config.Zap.Level,
		CutterWithLayout("2006-01"),
		CutterWithFormat(),
	)
	if c.config.Zap.LogInConsole {
		return zapcore.AddSync(zapcore.NewMultiWriteSyncer(os.Stdout, cutter))
	}
	return zapcore.AddSync(cutter)
}

func (z ZapConfig) Levels() []zapcore.Level {
	// zap的日志总共7种，等级从-1往上递增 Debug, Info, Warn, Error, DPanic, Panic, Fatal
	levels := make([]zapcore.Level, 0, 7)
	level, err := zapcore.ParseLevel(z.Level)
	if err != nil {
		level = zapcore.InfoLevel
	}
	// 收集大于[z.level]等级的日志
	for ; level <= zapcore.FatalLevel; level++ {
		levels = append(levels, level)
	}
	return levels
}

func (z ZapConfig) Encoder() zapcore.Encoder {
	config := zapcore.EncoderConfig{
		TimeKey:       "time",
		NameKey:       "name",
		LevelKey:      "level",
		CallerKey:     "caller",
		MessageKey:    "msg",
		StacktraceKey: "stacktrace",
		LineEnding:    zapcore.DefaultLineEnding,
		EncodeTime: func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(z.Prefix + t.Format(time.DateTime))
		},
		EncodeLevel:    z.LevelEncoder(),
		EncodeCaller:   zapcore.FullCallerEncoder, // 输出完整调用者信息位置
		EncodeDuration: zapcore.SecondsDurationEncoder,
	}
	if z.Format == "json" {
		return zapcore.NewJSONEncoder(config)
	}
	return zapcore.NewConsoleEncoder(config)
}

func (z ZapConfig) LevelEncoder() zapcore.LevelEncoder {
	switch {
	case z.EncodeLevel == "LowercaseLevelEncoder":
		return zapcore.LowercaseLevelEncoder
	case z.EncodeLevel == "LowercaseColorLevelEncoder":
		return zapcore.LowercaseColorLevelEncoder
	case z.EncodeLevel == "CapitalLevelEncoder":
		return zapcore.CapitalLevelEncoder
	case z.EncodeLevel == "CapitalColorLevelEncoder":
		return zapcore.CapitalColorLevelEncoder
	default:
		return zapcore.LowercaseLevelEncoder
	}
}
