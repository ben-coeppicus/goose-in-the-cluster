// Package ptr holds tiny generic pointer helpers shared across features.
package ptr

// To returns a pointer to v.
func To[T any](v T) *T { return &v }

// Deref returns *p, or the zero value when p is nil.
func Deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

// OrNil returns a pointer to v, or nil when v is the zero value. It is the
// shape the generated API types want for optional strings, numbers and enums.
func OrNil[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}

// SliceOrNil returns a pointer to s, or nil when s is empty.
func SliceOrNil[T any](s []T) *[]T {
	if len(s) == 0 {
		return nil
	}
	return &s
}
