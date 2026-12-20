// Package timex holds time helpers shared across features.
package timex

import "time"

// Parse reads an RFC 3339 timestamp (with or without fractional seconds) as
// stored in the SQLite event log and returns it in UTC. Unparseable input
// yields the zero time.
func Parse(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}

// Format renders t as RFC 3339 with nanoseconds in UTC, the inverse of Parse.
func Format(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// OrNil returns a pointer to t, or nil when t is the zero time.
func OrNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// Ptr renders t as an RFC 3339 (second precision) UTC string pointer, the
// shape the generated API types use for timestamps.
func Ptr(t time.Time) *string {
	s := t.UTC().Format(time.RFC3339)
	return &s
}
