// Package logger builds the structured JSON logger used across the service
// (AGENTS.md §7). It never logs secrets — sensitive values are wrapped in types
// that redact themselves.
package logger

import (
	"log/slog"
	"os"
)

// New returns a JSON slog.Logger at the given level (debug|info|warn|error).
func New(level string) *slog.Logger {
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(level)})
	return slog.New(h)
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
