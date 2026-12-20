// Package jsonx provides helpers for the JSON-document columns in the SQLite
// schema (settings, evidence, unlocks, payloads, ...). Content and runtime
// blobs are stored as TEXT and (un)marshalled at the service boundary.
package jsonx

import "encoding/json"

// ToString marshals v to a JSON string for storage. On failure it returns
// "null" rather than panicking; callers store well-typed values.
func ToString(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}

// Strings decodes a JSON string-array column, returning nil when empty/invalid.
func Strings(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return out
}

// Unmarshal decodes a JSON column into v.
func Unmarshal(s string, v any) error {
	return json.Unmarshal([]byte(s), v)
}

// Raw returns the column as json.RawMessage (nil-safe).
func Raw(s string) json.RawMessage {
	if s == "" {
		return json.RawMessage("{}")
	}
	return json.RawMessage(s)
}
