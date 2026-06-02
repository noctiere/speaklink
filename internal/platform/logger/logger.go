package platform_logger

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type CtxKeyLogger string

const ctxKeyLogger = "logger"

type Logger struct {
	*zap.Logger
}

func NewLogger(cfg Config) (*Logger, error) {
	baseLevel := zapcore.InfoLevel
	if err := baseLevel.UnmarshalText([]byte(cfg.Level)); err != nil {
		baseLevel = zapcore.InfoLevel
	}

	var encoder zapcore.Encoder
	if strings.ToLower(cfg.Encoder) == "json" {
		config := zap.NewProductionEncoderConfig()
		config.EncodeTime = zapcore.ISO8601TimeEncoder
		encoder = zapcore.NewJSONEncoder(config)
	} else {
		config := zap.NewDevelopmentEncoderConfig()
		config.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncodeTime = zapcore.ISO8601TimeEncoder
		encoder = zapcore.NewConsoleEncoder(config)
	}

	if err := os.MkdirAll(cfg.Dir, 0755); err != nil {
		return nil, fmt.Errorf("creating log directory: %w", err)
	}

	stdoutWriter := zapcore.Lock(os.Stdout)

	allLogWriter := zapcore.AddSync(&lumberjack.Logger{
		Filename:   filepath.Join(cfg.Dir, "app.log"),
		MaxSize:    cfg.MaxSizeMB,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAgeDays,
		Compress:   true,
	})

	errorLogWriter := zapcore.AddSync(&lumberjack.Logger{
		Filename:   filepath.Join(cfg.Dir, "error.log"),
		MaxSize:    cfg.MaxSizeMB,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAgeDays,
		Compress:   true,
	})

	generalCore := zapcore.NewCore(
		encoder,
		zapcore.NewMultiWriteSyncer(stdoutWriter, allLogWriter),
		zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
			return lvl >= baseLevel
		}),
	)

	errorCore := zapcore.NewCore(
		encoder,
		errorLogWriter,
		zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
			return lvl >= zapcore.ErrorLevel
		}),
	)

	core := zapcore.NewTee(generalCore, errorCore)

	logger := zap.New(core, zap.AddCaller())

	return &Logger{logger}, nil
}

func PutInContext(r *http.Request, log *Logger) context.Context {
	ctx := r.Context()
	if ctx.Value(ctxKeyLogger) != nil {
		panic(fmt.Sprintf("logger already exists in context for HTTP request %s %s", r.Method, r.URL.Path))
	}
	return context.WithValue(ctx, ctxKeyLogger, log)
}

func GetFromContext(r *http.Request) *Logger {
	ctx := r.Context()
	if v := ctx.Value(ctxKeyLogger); v != nil {
		if logger, ok := v.(*Logger); !ok {
			panic(fmt.Sprintf("logger has incorrect type in context for HTTP request %s %s", r.Method, r.URL.Path))
		} else {
			return logger
		}
	}
	panic(fmt.Sprintf("logger not found in context for HTTP request %s %s, found: %v", r.Method, r.URL.Path, ctx.Value(ctxKeyLogger)))
}
