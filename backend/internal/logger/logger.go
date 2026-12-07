// Package logger builds the process-wide structured logger.
package logger

import (
	"log/slog"
	"os"
)

// New returns a JSON logger that writes to stdout, which is where Docker
// collects container logs. config.Load already rejects unknown levels,
// but if one slips through we fall back to info rather than failing.
func New(level string) *slog.Logger {
	// slog parses names such as "debug", "info", "warn" and "error".
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}

	// JSON output is machine-readable, so logs can be filtered with jq
	// or shipped to a log system without extra parsing.
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})

	// Every line carries the service name, which helps when the logs of
	// backend and simulator are read together (docker compose logs).
	return slog.New(handler).With("service", "backend")
}
