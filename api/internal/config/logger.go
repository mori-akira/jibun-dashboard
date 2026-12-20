package config

import (
	"log/slog"
	"os"
)

// SetupLogger makes slog write JSON lines to stdout, which CloudWatch Logs collects from Lambda.
func SetupLogger(cfg Config) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))
}
