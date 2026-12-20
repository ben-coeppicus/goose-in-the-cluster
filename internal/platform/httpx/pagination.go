package httpx

import "strconv"

// Pagination defaults from the shared Limit parameter (api/components/parameters).
const (
	DefaultLimit = 50
	MaxLimit     = 200
)

// ParseLimit clamps a raw limit pointer into [1, MaxLimit], defaulting to
// DefaultLimit when nil or non-positive.
func ParseLimit(raw *int) int {
	if raw == nil || *raw <= 0 {
		return DefaultLimit
	}
	if *raw > MaxLimit {
		return MaxLimit
	}
	return *raw
}

// NextCursor returns the cursor for the next page: when a full page of items
// was returned, the last item's opaque id; otherwise nil (no more pages).
func NextCursor(count, limit int, lastID string) *string {
	if count < limit || lastID == "" {
		return nil
	}
	return &lastID
}

// ParseSeqCursor decodes a numeric cursor (trail/replay seq) into an offset.
// An empty cursor starts at 0.
func ParseSeqCursor(cursor *string) int {
	if cursor == nil || *cursor == "" {
		return 0
	}
	n, err := strconv.Atoi(*cursor)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// SeqCursor encodes a numeric next-cursor from an offset and page size.
func SeqCursor(offset, count, limit int) *string {
	if count < limit {
		return nil
	}
	s := strconv.Itoa(offset + count)
	return &s
}
