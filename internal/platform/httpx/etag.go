package httpx

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
)

// ETag computes a strong entity tag from arbitrary bytes.
func ETag(b []byte) string {
	sum := sha256.Sum256(b)
	return `"` + hex.EncodeToString(sum[:16]) + `"`
}

// WriteJSONCached renders v as JSON with an ETag, honoring If-None-Match with a
// 304 when the client already has the current representation (hot reads:
// vitals, dashboards — api.md caching convention).
func WriteJSONCached(w http.ResponseWriter, r *http.Request, status int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		WriteError(w, err)
		return
	}
	tag := ETag(b)
	w.Header().Set("ETag", tag)
	if match := r.Header.Get("If-None-Match"); match != "" && etagMatches(match, tag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

// etagMatches reports whether an If-None-Match header value contains tag.
// Handles comma-separated lists and the wildcard.
func etagMatches(header, tag string) bool {
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "*" || part == tag || strings.TrimPrefix(part, "W/") == tag {
			return true
		}
	}
	return false
}
