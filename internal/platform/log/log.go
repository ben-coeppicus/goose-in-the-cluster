// Package log wires charm.land/log/v2 into goose with configuration-driven
// level and format. Both binaries default to structured JSON; the CLI's
// styled terminal output is a separate concern (lipgloss), not the logger.
package log

import (
	"fmt"
	"io"
	"os"
	"time"

	charmlog "charm.land/log/v2"
)

// Options configures a logger. Zero values fall back to the goose defaults:
// level info, format json, output to stderr.
type Options struct {
	Level  string    // debug, info, warn or error
	Format string    // json, text or logfmt
	Writer io.Writer // defaults to os.Stderr
	Prefix string    // optional logger prefix
}

// New builds a Charm logger from the options.
func New(o Options) (*charmlog.Logger, error) {
	level := o.Level
	if level == "" {
		level = "info"
	}
	lvl, err := charmlog.ParseLevel(level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", level, err)
	}

	format := o.Format
	if format == "" {
		format = "json"
	}
	var formatter charmlog.Formatter
	switch format {
	case "json":
		formatter = charmlog.JSONFormatter
	case "text":
		formatter = charmlog.TextFormatter
	case "logfmt":
		formatter = charmlog.LogfmtFormatter
	default:
		return nil, fmt.Errorf("invalid log format %q (want json, text or logfmt)", format)
	}

	w := o.Writer
	if w == nil {
		w = os.Stderr
	}

	return charmlog.NewWithOptions(w, charmlog.Options{
		Level:           lvl,
		Formatter:       formatter,
		ReportTimestamp: true,
		TimeFormat:      time.RFC3339,
		Prefix:          o.Prefix,
	}), nil
}
