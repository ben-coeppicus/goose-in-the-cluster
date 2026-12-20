package events

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
)

// sseKeepalive is the comment interval that keeps proxies from closing an idle
// stream and lets the operator detect dead connections.
const sseKeepalive = 15 * time.Second

// ServeSSE streams the session event log to the authenticated principal:
// it replays buffered events after Last-Event-ID, then continues live. The
// SSE id equals the event ULID so reconnects resume exactly (api.md).
func (b *Bus) ServeSSE(w http.ResponseWriter, r *http.Request, p httpx.Principal, topics []string, lastEventID string) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httpx.WriteError(w, fmt.Errorf("streaming unsupported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	ctx := r.Context()
	live, cancel := b.subscribe(p, topics)
	defer cancel()

	lastSent := lastEventID
	// Replay buffered events after the resume point, then go live. Subscribe
	// first so nothing published during replay is lost; dedup by ULID order.
	replay, err := b.Replay(ctx, lastEventID, p, topics, 1000)
	if err == nil {
		for _, ev := range replay {
			if !writeSSE(w, ev) {
				return
			}
			lastSent = ev.ID
			flusher.Flush()
		}
	}

	ticker := time.NewTicker(sseKeepalive)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-live:
			// Skip anything already covered by the replay (ULIDs sort by time).
			if lastSent != "" && ev.ID <= lastSent {
				continue
			}
			if !writeSSE(w, ev) {
				return
			}
			lastSent = ev.ID
			flusher.Flush()
		case <-ticker.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// writeSSE emits one event frame; it returns false when the connection is gone.
func writeSSE(w http.ResponseWriter, ev Event) bool {
	data, err := json.Marshal(ev)
	if err != nil {
		return true
	}
	if _, err := fmt.Fprintf(w, "id: %s\nevent: %s\ndata: %s\n\n", ev.ID, ev.Type, data); err != nil {
		return false
	}
	return true
}

// ParseTopics splits a comma-separated topics query value.
func ParseTopics(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// LastEventID resolves the resume point from the Last-Event-ID header or the
// ?lastEventId query fallback.
func LastEventID(r *http.Request) string {
	if v := r.Header.Get("Last-Event-ID"); v != "" {
		return v
	}
	return r.URL.Query().Get("lastEventId")
}
