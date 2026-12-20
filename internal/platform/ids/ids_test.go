package ids

import (
	"testing"
	"time"
)

func TestNewIsValidAndOrdered(t *testing.T) {
	a := New()
	b := New()
	if !Valid(a) || !Valid(b) {
		t.Fatalf("invalid ulids: %s %s", a, b)
	}
	if a >= b {
		t.Fatalf("expected monotonic order, got %s then %s", a, b)
	}
}

func TestTimeRoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	id := NewAt(now)
	got, err := Time(id)
	if err != nil {
		t.Fatalf("time: %v", err)
	}
	if !got.Equal(now) {
		t.Fatalf("time mismatch: got %s want %s", got, now)
	}
}

func TestValidRejectsGarbage(t *testing.T) {
	for _, s := range []string{"", "not-a-ulid", "01J"} {
		if Valid(s) {
			t.Errorf("Valid(%q) = true, want false", s)
		}
	}
}
