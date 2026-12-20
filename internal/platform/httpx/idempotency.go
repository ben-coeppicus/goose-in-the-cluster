package httpx

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

// idempotencyTTL is the dedup window for Idempotency-Key (api.md: 24h).
const idempotencyTTL = 24 * time.Hour

// recorder captures a response so a successful mutation can be replayed.
type recorder struct {
	http.ResponseWriter
	status      int
	body        bytes.Buffer
	contentType string
	wroteHeader bool
}

func (r *recorder) WriteHeader(code int) {
	if !r.wroteHeader {
		r.status = code
		r.contentType = r.Header().Get("Content-Type")
		r.wroteHeader = true
		r.ResponseWriter.WriteHeader(code)
	}
}

func (r *recorder) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// Flush lets SSE and streaming responses pass through when the underlying
// writer supports it.
func (r *recorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Idempotency deduplicates mutating POSTs carrying an Idempotency-Key for 24h.
// A replay returns the original successful response; a reused key with a
// different request body is rejected (422). Only 2xx responses are stored so
// failed attempts remain retryable.
func Idempotency(st *store.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("Idempotency-Key")
			if key == "" || r.Method != http.MethodPost {
				next.ServeHTTP(w, r)
				return
			}
			ctx := r.Context()

			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
			if err != nil {
				WriteError(w, apperr.BadRequest(apperr.CodeInvalidRequest, "unreadable request body"))
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			hash := requestHash(r.Method, r.URL.Path, body)

			if existing, err := st.Q.GetIdempotencyKey(ctx, key); err == nil {
				if existing.RequestHash != hash {
					WriteError(w, apperr.Unprocessable("idempotency-key-reused",
						"Idempotency-Key was already used with a different request"))
					return
				}
				w.Header().Set("Content-Type", existing.ContentType)
				w.Header().Set("Idempotency-Replayed", "true")
				w.WriteHeader(int(existing.StatusCode))
				_, _ = w.Write([]byte(existing.Response))
				return
			}

			rec := &recorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			if rec.status >= 200 && rec.status < 300 {
				saveIdempotency(ctx, st, key, r.Method, r.URL.Path, hash, rec)
			}
		})
	}
}

func saveIdempotency(ctx context.Context, st *store.Store, key, method, path, hash string, rec *recorder) {
	ct := rec.contentType
	if ct == "" {
		ct = "application/json; charset=utf-8"
	}
	_ = st.Q.SaveIdempotencyKey(ctx, storegen.SaveIdempotencyKeyParams{
		Key:         key,
		Method:      method,
		Path:        path,
		RequestHash: hash,
		StatusCode:  int64(rec.status),
		Response:    rec.body.String(),
		ContentType: ct,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	})
}

func requestHash(method, path string, body []byte) string {
	h := sha256.New()
	h.Write([]byte(method))
	h.Write([]byte{0})
	h.Write([]byte(path))
	h.Write([]byte{0})
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// CleanupIdempotency removes expired keys; call periodically.
func CleanupIdempotency(ctx context.Context, st *store.Store) error {
	cutoff := time.Now().UTC().Add(-idempotencyTTL).Format(time.RFC3339)
	return st.Q.DeleteExpiredIdempotencyKeys(ctx, cutoff)
}
