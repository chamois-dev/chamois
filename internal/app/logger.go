package app

import (
	"log/slog"
	"os"

	"github.com/chamois-dev/chamois/internal/config"
)

// initLogger initializes default `slog` logger,
// and sets the log level.
// If the log level is invalid, it will fallback to `INFO`.
func initLogger(cfg *config.Config) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		// Fallback to `INFO` level.
		level = slog.LevelInfo
	}

	handler := slog.NewTextHandler(
		os.Stdout,
		&slog.HandlerOptions{
			Level: level,
		},
	)
	slog.SetDefault(slog.New(handler))

	slog.Info(
		"initialized logger",
		"level", level.String(),
		"cfg_level", cfg.LogLevel,
	)
}
