package apperr

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

func TestWrapLogsTheRealCauseOfUnexpectedErrors(t *testing.T) {
	buf := captureLog(t)
	got := Wrap(errors.New("apply Deployment onboarding/hello-goose: forbidden"))
	if e, ok := got.(*Error); !ok || e.Status != 500 || strings.Contains(e.Message, "forbidden") {
		t.Fatalf("client-facing error must be a generic 500, got %#v", got)
	}
	if !strings.Contains(buf.String(), "apply Deployment onboarding/hello-goose: forbidden") {
		t.Fatalf("real cause must be logged, log: %q", buf.String())
	}
}

func TestWrapPassesKnownErrorsThroughQuietly(t *testing.T) {
	buf := captureLog(t)
	in := NotFound("no-such-thing", "nope")
	if Wrap(in) != error(in) {
		t.Fatal("known errors must pass through unchanged")
	}
	if Wrap(nil) != nil {
		t.Fatal("nil stays nil")
	}
	if buf.Len() != 0 {
		t.Fatalf("expected errors must not be logged: %q", buf.String())
	}
}
