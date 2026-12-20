package timex

import (
	"testing"
	"time"
)

func TestParseRoundTrip(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC)
	if got := Parse(Format(now)); !got.Equal(now) {
		t.Fatalf("got %v want %v", got, now)
	}
	if got := Parse("2026-01-02T03:04:05Z"); got.Second() != 5 {
		t.Fatalf("plain RFC3339: %v", got)
	}
	if !Parse("garbage").IsZero() {
		t.Fatal("garbage should be zero")
	}
}

func TestOrNil(t *testing.T) {
	if OrNil(time.Time{}) != nil {
		t.Fatal("zero should be nil")
	}
	if OrNil(time.Now()) == nil {
		t.Fatal("non-zero should be ptr")
	}
}

func TestPtr(t *testing.T) {
	got := Ptr(time.Date(2026, 1, 2, 3, 4, 5, 9, time.FixedZone("x", 3600)))
	if got == nil || *got != "2026-01-02T02:04:05Z" {
		t.Fatalf("got %v", got)
	}
}
