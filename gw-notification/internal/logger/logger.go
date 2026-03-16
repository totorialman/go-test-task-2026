package logger

import (
	"os"
	"strings"

	"log/slog"
)

func InitLogger(serviceName string) (*slog.Logger, error) {
	level := getLogLevel()

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})

	logger := slog.New(handler)

	logger = logger.With(slog.String("service", serviceName))

	logger.Info("logger initialized", "level", level.String())

	return logger, nil
}

func getLogLevel() slog.Level {
	levelStr := os.Getenv("LOG_LEVEL")
	if levelStr == "" {
		levelStr = "info"
	}

	switch strings.ToLower(levelStr) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
