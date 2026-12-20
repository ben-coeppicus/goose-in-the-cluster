// Package dbx holds small helpers for talking to SQLite through sqlc types.
package dbx

// BoolInt maps a bool to SQLite's 0/1 integer convention in the caller's
// integer type, e.g. dbx.BoolInt[int64](solo).
func BoolInt[T ~int | ~int64](b bool) T {
	if b {
		return 1
	}
	return 0
}
