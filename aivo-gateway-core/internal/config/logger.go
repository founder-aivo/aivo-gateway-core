package config

import (
	"log/slog"
	"os"
)

// InitStructuredLogger initializes the global slog JSON logger.
// ALL logging MUST use log/slog. No fmt.Print, no log.Printf.
func InitStructuredLogger(env string) {
	var level slog.Level
	if env == "staging" {
		level = slog.LevelDebug
	} else {
		level = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
}