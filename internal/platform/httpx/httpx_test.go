package httpx

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
)

func TestNegotiateLanguage(t *testing.T) {
	cases := []struct {
		header string
		want   string
	}{
		{"", "en"},
		{"de", "de"},
		{"fr-CA,fr;q=0.9,en;q=0.8", "fr"},
		{"es-MX", "es"},
		{"zh-Hant", "zh-Hant"},
		{"zh-Hans", "zh-Hans"},
		{"zh", "zh-Hant"},
		{"en;q=0.2,de;q=0.9", "de"},
		{"xx,yy", "en"},
		{"de;q=0", "en"},
	}
	for _, c := range cases {
		if got := NegotiateLanguage(c.header); got != c.want {
			t.Errorf("NegotiateLanguage(%q) = %q, want %q", c.header, got, c.want)
		}
	}
}

func TestParseLimit(t *testing.T) {
	if got := ParseLimit(nil); got != DefaultLimit {
		t.Errorf("nil limit = %d, want %d", got, DefaultLimit)
	}
	over := 1000
	if got := ParseLimit(&over); got != MaxLimit {
		t.Errorf("over limit = %d, want %d", got, MaxLimit)
	}
	ten := 10
	if got := ParseLimit(&ten); got != 10 {
		t.Errorf("limit = %d, want 10", got)
	}
}

func TestNextCursor(t *testing.T) {
	if c := NextCursor(50, 50, "abc"); c == nil || *c != "abc" {
		t.Errorf("full page should yield cursor, got %v", c)
	}
	if c := NextCursor(10, 50, "abc"); c != nil {
		t.Errorf("partial page should yield nil, got %v", c)
	}
}

func TestWriteJSONCachedETag(t *testing.T) {
	body := map[string]string{"hello": "world"}
	r := httptest.NewRequest("GET", "/x", nil)
	w := httptest.NewRecorder()
	WriteJSONCached(w, r, 200, body)
	tag := w.Header().Get("ETag")
	if tag == "" {
		t.Fatal("expected ETag")
	}
	// Second request with matching If-None-Match returns 304.
	r2 := httptest.NewRequest("GET", "/x", nil)
	r2.Header.Set("If-None-Match", tag)
	w2 := httptest.NewRecorder()
	WriteJSONCached(w2, r2, 200, body)
	if w2.Code != 304 {
		t.Fatalf("expected 304, got %d", w2.Code)
	}
}

func TestWriteErrorLogsUnexpectedErrorsButDoesNotLeakThem(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	rec := httptest.NewRecorder()
	WriteError(rec, errors.New("kaboom: secret detail"))

	if rec.Code != 500 {
		t.Fatalf("status %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "kaboom") {
		t.Fatalf("internal detail leaked to the client: %s", rec.Body)
	}
	if !strings.Contains(buf.String(), "kaboom: secret detail") {
		t.Fatalf("the real error must be logged server-side, log was: %q", buf.String())
	}
}

func TestWriteErrorDoesNotLogExpectedErrors(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	WriteError(httptest.NewRecorder(), apperr.NotFound("no-such-thing", "nope"))
	if buf.Len() != 0 {
		t.Fatalf("expected errors (404) must not be logged as errors: %q", buf.String())
	}
}
