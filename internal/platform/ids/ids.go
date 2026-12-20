// Package ids generates and validates ULIDs — the runtime identifier for
// sessions, runs, players, events and jobs. ULIDs are time-sortable, which the
// event log and cursor pagination rely on (Last-Event-ID resume, replay order).
package ids

import (
	"crypto/rand"
	"fmt"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

// monotonic entropy source guarded by a mutex so concurrent ULID generation in
// the same millisecond stays strictly ordered (important for the event log).
var (
	entropyMu sync.Mutex
	entropy   = ulid.Monotonic(rand.Reader, 0)
)

// New returns a fresh ULID string for the current time.
func New() string {
	return NewAt(time.Now())
}

// NewAt returns a ULID string for a specific time (used when replaying or
// restoring snapshots where the original timestamp must be preserved).
func NewAt(t time.Time) string {
	entropyMu.Lock()
	defer entropyMu.Unlock()
	id, err := ulid.New(ulid.Timestamp(t), entropy)
	if err != nil {
		// rand.Reader never fails in practice; fall back to a zero-entropy id.
		return ulid.MustNew(ulid.Timestamp(t), rand.Reader).String()
	}
	return id.String()
}

// Valid reports whether s is a well-formed ULID.
func Valid(s string) bool {
	_, err := ulid.ParseStrict(s)
	return err == nil
}

// Time extracts the timestamp encoded in a ULID.
func Time(s string) (time.Time, error) {
	id, err := ulid.ParseStrict(s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse ulid: %w", err)
	}
	return ulid.Time(id.Time()), nil
}

// Timestamp returns the RFC3339 UTC time encoded in a ULID, or the zero time.
func Timestamp(s string) time.Time {
	t, err := Time(s)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}
