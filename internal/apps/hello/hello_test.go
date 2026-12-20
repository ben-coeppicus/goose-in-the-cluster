package hello

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}

func TestBadGreetExitsTwoWithClearLastLine(t *testing.T) {
	var out bytes.Buffer
	code := Run(context.Background(), []string{"--greet=wrld"}, &out)
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	last := lastLine(out.String())
	if !strings.Contains(last, `"wrld"`) || !strings.Contains(last, "world, goose") {
		t.Fatalf("last line should name the bad value and the valid ones, got %q", last)
	}
}

func TestMissingArgExitsTwo(t *testing.T) {
	var out bytes.Buffer
	if code := Run(context.Background(), nil, &out); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(lastLine(out.String()), "--greet") {
		t.Fatalf("should mention --greet, got %q", out.String())
	}
}

func TestGoodGreetServes(t *testing.T) {
	h, err := Handler("goose")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "Hello, goose!" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestHandlerRejectsUnknownGreet(t *testing.T) {
	if _, err := Handler("wrld"); err == nil {
		t.Fatal("expected error")
	}
}
