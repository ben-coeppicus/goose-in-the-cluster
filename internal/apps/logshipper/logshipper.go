// Package logshipper is GaggleCorp's log-shipper: neighbouring apps POST log
// lines to it; it keeps a bounded ring, serves them back per app, and
// optionally forwards to a sink. It never touches node files (no hostPath, no
// privileged mode), so it runs under the pod-security level the modules teach.
package logshipper

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml (and the capstone module).
const Version = "1.1.0"

const (
	ringSize = 10000
	maxBody  = 64 << 10
	maxRead  = 1000
	// maxLine caps one stored line, so the ring has a byte budget (10000 x 4 KiB)
	// instead of 10000 whole request bodies.
	maxLine       = 4 << 10
	truncatedMark = " …[truncated]"
)

type line struct{ app, text string }

// Service is the bounded log ring and its optional forwarder.
type Service struct {
	mu   sync.Mutex
	ring []line
	head int // index of the oldest line once the ring is full

	received, forwarded, failed atomic.Int64
	fwd                         chan string
}

// Mount registers the shipper routes. sinkURL, when non-empty, receives every
// accepted batch in the background.
func Mount(app *appkit.App, sinkURL string) *Service {
	s := &Service{fwd: make(chan string, 256)}
	app.Fault = appkit.Sabotage("")
	if sinkURL != "" {
		go s.forward(app, sinkURL)
	}
	app.Mux().HandleFunc("POST /logs", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "log-shipper unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		name := r.URL.Query().Get("app")
		if name == "" {
			http.Error(w, "need ?app=<name>", http.StatusBadRequest)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			http.Error(w, "unreadable body", http.StatusBadRequest)
			return
		}
		for _, l := range strings.Split(strings.TrimRight(string(body), "\n"), "\n") {
			s.add(name, l)
		}
		select {
		case s.fwd <- string(body):
		default: // forwarder is behind or absent: never block a shipper request
		}
		w.WriteHeader(http.StatusAccepted)
	})
	app.Mux().HandleFunc("GET /logs", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.URL.Query().Get("n"))
		if err != nil || n < 1 {
			n = 100
		}
		writeJSON(w, s.recent(r.URL.Query().Get("app"), min(n, maxRead)))
	})
	app.Mux().HandleFunc("GET /sink/status", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]int64{"received": s.received.Load(), "forwarded": s.forwarded.Load(), "failed": s.failed.Load(), "buffered": int64(s.len())})
	})
	app.SetReady(true)
	return s
}

func (s *Service) add(app, text string) {
	if len(text) > maxLine {
		text = text[:maxLine] + truncatedMark
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.ring) < ringSize {
		s.ring = append(s.ring, line{app, text})
	} else {
		s.ring[s.head] = line{app, text}
		s.head = (s.head + 1) % ringSize
	}
	s.received.Add(1)
}

func (s *Service) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.ring)
}

// recent returns the newest n lines of app (all apps when empty), oldest first.
func (s *Service) recent(app string, n int) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []string{}
	for i := len(s.ring) - 1; i >= 0 && len(out) < n; i-- {
		l := s.ring[(s.head+i)%len(s.ring)]
		if app == "" || l.app == app {
			out = append(out, l.text)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func (s *Service) forward(app *appkit.App, sink string) {
	client := &http.Client{Timeout: 2 * time.Second}
	for {
		select {
		case <-app.Context().Done():
			return
		case batch := <-s.fwd:
			resp, err := client.Post(sink, "text/plain", bytes.NewReader([]byte(batch)))
			if err != nil || resp.StatusCode >= 300 {
				s.failed.Add(1)
				app.Log.Warn("sink delivery failed", "sink", sink)
			} else {
				s.forwarded.Add(1)
			}
			if resp != nil {
				_ = resp.Body.Close()
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
