// Package ingest is telemetry-ingest: it accepts device telemetry batches and
// buffers them in memory until a periodic flush. There is deliberately no
// backpressure, so a flood grows the buffer past the pod's 64Mi limit and the
// kernel OOM-kills it — the manner of death is the clue (Fleet Fever).
package ingest

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.3.0"

// flushEvery is how often the buffer is "written downstream" and emptied.
const flushEvery = 60 * time.Second

// Store is the in-memory telemetry buffer.
type Store struct {
	mu     sync.Mutex
	chunks [][]byte
	bytes  int64
	last   time.Time
}

// NewStore returns an empty buffer.
func NewStore() *Store { return &Store{last: time.Now()} }

// Append retains a copy of one accepted batch.
func (s *Store) Append(p []byte) {
	c := append([]byte(nil), p...)
	s.mu.Lock()
	s.chunks = append(s.chunks, c)
	s.bytes += int64(len(c))
	s.mu.Unlock()
}

// BufferedBytes reports retained payload bytes.
func (s *Store) BufferedBytes() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bytes
}

// Tick flushes the buffer when flushEvery has passed since the last flush.
// It reports whether it flushed.
func (s *Store) Tick(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.Sub(s.last) < flushEvery {
		return false
	}
	s.chunks, s.bytes, s.last = nil, 0, now
	return true
}

// Mount registers /ingest, the buffer metric and the flush loop (which stops
// when the app's Run returns).
func Mount(app *appkit.App) *Store {
	s := NewStore()
	app.Fault = appkit.Sabotage("")
	app.Registry().MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{Name: "telemetry_buffered_bytes", Help: "Bytes buffered awaiting flush."},
		func() float64 { return float64(s.BufferedBytes()) }))
	app.Mux().HandleFunc("POST /ingest", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "ingest unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		var b struct {
			DeviceID string            `json:"deviceId"`
			Readings []json.RawMessage `json:"readings"`
		}
		if err != nil || json.Unmarshal(body, &b) != nil || b.DeviceID == "" {
			http.Error(w, "need {deviceId, readings[]}", http.StatusBadRequest)
			return
		}
		s.Append(body)
		w.WriteHeader(http.StatusAccepted)
	})
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-app.Context().Done():
				return
			case now := <-t.C:
				if s.Tick(now) {
					app.Log.Info("buffer flushed", "buffered_bytes", 0)
				} else {
					app.Log.Info("buffering", "buffered_bytes", s.BufferedBytes())
				}
			}
		}
	}()
	app.SetReady(true)
	return s
}
