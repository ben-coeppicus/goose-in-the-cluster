package appkit

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"
)

// NewLogger returns a JSON logger on stdout tagged with the app name. The
// level comes from LOG_LEVEL (debug|info|warn|error, default info). When
// $GOOSE_LOG_SHIPPER names an in-cluster log-shipper URL, every line is also
// posted there (best effort, never blocking the app).
func NewLogger(app string) *slog.Logger {
	return newLogger(app, os.Stdout, os.Getenv("GOOSE_LOG_SHIPPER"), os.Getenv("LOG_LEVEL"))
}

func newLogger(app string, out io.Writer, shipper, level string) *slog.Logger {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}
	var refused string
	if shipper != "" {
		base, ok := ClusterURL(shipper)
		if ok {
			out = io.MultiWriter(out, startShipping(app, base))
		} else {
			refused = shipper
		}
	}
	log := slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: lvl})).With("app", app)
	if refused != "" {
		log.Error("ignoring GOOSE_LOG_SHIPPER: not an in-cluster URL", "key", "GOOSE_LOG_SHIPPER", "value", refused)
	}
	return log
}

const (
	shipQueue = 512             // lines waiting to go; more are dropped
	shipBatch = 64              // most lines per request
	shipEvery = 1 * time.Second // flush interval
)

// shipWriter queues log lines for the shipper goroutine. A full queue drops
// the line: shipping is best effort and must never slow or grow the app.
type shipWriter struct{ ch chan []byte }

func (w *shipWriter) Write(p []byte) (int, error) {
	select {
	case w.ch <- append([]byte(nil), p...):
	default:
	}
	return len(p), nil
}

func startShipping(app, base string) *shipWriter {
	w := &shipWriter{ch: make(chan []byte, shipQueue)}
	target := base + "/logs?app=" + url.QueryEscape(app)
	client := &http.Client{Timeout: 2 * time.Second}
	go func() {
		tick := time.NewTicker(shipEvery)
		defer tick.Stop()
		var buf bytes.Buffer
		n := 0
		flush := func() {
			if n == 0 {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(buf.Bytes())); err == nil {
				if r, err := client.Do(req); err == nil {
					_ = r.Body.Close()
				}
			}
			buf.Reset()
			n = 0
		}
		for {
			select {
			case line := <-w.ch:
				buf.Write(line)
				if n++; n >= shipBatch || buf.Len() > 32<<10 {
					flush()
				}
			case <-tick.C:
				flush()
			}
		}
	}()
	return w
}
