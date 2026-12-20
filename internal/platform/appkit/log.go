package appkit

import (
	"log/slog"
	"os"
)

// NewLogger returns a JSON logger on stdout tagged with the app name. The
// level comes from LOG_LEVEL (debug|info|warn|error, default info).
func NewLogger(app string) *slog.Logger {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(os.Getenv("LOG_LEVEL"))); err != nil {
		lvl = slog.LevelInfo
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return slog.New(h).With("app", app)
}
