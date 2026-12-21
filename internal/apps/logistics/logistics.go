// Package logistics is GaggleCorp's logistics-api: a bounded in-memory
// shipment book that retail-core and media-stream call.
package logistics

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml (and the capstone module).
const Version = "2.3.0"

// maxShipments bounds memory: the oldest shipment is dropped past this many.
const maxShipments = 5000

// listMax is how many of the newest shipments GET /shipments returns.
const listMax = 20

type shipment struct {
	ID    string `json:"id"`
	Order string `json:"order"`
	Dest  string `json:"dest"`
}

// Service holds the bounded shipment book.
type Service struct {
	mu    sync.Mutex
	next  int
	byID  map[string]shipment
	order []string
}

// Mount registers the logistics routes and wires sabotage into readiness.
func Mount(app *appkit.App) *Service {
	s := &Service{byID: map[string]shipment{}}
	app.Fault = appkit.Sabotage("")
	created := prometheus.NewCounter(prometheus.CounterOpts{Name: "logistics_shipments_total", Help: "Shipments created."})
	app.Registry().MustRegister(created)
	app.Mux().HandleFunc("POST /shipments", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "logistics unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		var req struct{ Order, Dest string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.Order == "" || req.Dest == "" {
			http.Error(w, "need {order, dest}", http.StatusBadRequest)
			return
		}
		sh := s.create(req.Order, req.Dest)
		created.Inc()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(sh)
	})
	app.Mux().HandleFunc("GET /shipments", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "logistics unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s.newest(listMax))
	})
	app.Mux().HandleFunc("GET /shipments/{id}", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "logistics unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		s.mu.Lock()
		sh, ok := s.byID[r.PathValue("id")]
		s.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sh)
	})
	app.SetReady(true)
	return s
}

func (s *Service) create(order, dest string) shipment {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	sh := shipment{ID: "sh-" + strconv.Itoa(s.next), Order: order, Dest: dest}
	s.byID[sh.ID] = sh
	s.order = append(s.order, sh.ID)
	if len(s.order) > maxShipments {
		delete(s.byID, s.order[0])
		s.order = s.order[1:]
	}
	return sh
}

// newest returns up to n shipments, newest first (never nil, so it encodes as []).
func (s *Service) newest(n int) []shipment {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]shipment, 0, n)
	for i := len(s.order) - 1; i >= 0 && len(out) < n; i-- {
		out = append(out, s.byID[s.order[i]])
	}
	return out
}

func (s *Service) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID)
}
