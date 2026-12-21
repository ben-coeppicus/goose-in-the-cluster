// Package payments is Honkart's payments service: an idempotent in-memory
// charge ledger that refuses traffic when its config is sabotaged.
package payments

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

const maxCharges = 5000

type charge struct {
	ID     string `json:"id"`
	Order  string `json:"order"`
	Amount int    `json:"amount"`
	Status string `json:"status"`
	key    string // the Idempotency-Key it was captured under; dropped with the charge
}

// Service holds the bounded charge ledger.
type Service struct {
	mu      sync.Mutex
	next    int
	byID    map[string]charge
	ids     []string
	byKey   map[string]string
	app     *appkit.App
	charges prometheus.Counter
}

// Mount registers the payments routes, wires sabotage into readiness and
// marks the app ready.
func Mount(app *appkit.App) *Service {
	s := &Service{app: app, byID: map[string]charge{}, byKey: map[string]string{},
		charges: prometheus.NewCounter(prometheus.CounterOpts{Name: "payments_charges_total", Help: "Charges captured."})}
	app.Registry().MustRegister(s.charges)
	app.Fault = appkit.Sabotage("")
	app.Mux().HandleFunc("POST /charges", s.post)
	app.Mux().HandleFunc("GET /charges/{id}", s.get)
	app.SetReady(true)
	return s
}

// capture records a charge; a repeated non-empty key returns the first charge.
func (s *Service) capture(order string, amount int, key string) charge {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key != "" {
		if id, ok := s.byKey[key]; ok {
			if c, ok := s.byID[id]; ok {
				return c
			}
		}
	}
	s.next++
	c := charge{ID: "ch-" + strconv.Itoa(s.next), Order: order, Amount: amount, Status: "captured", key: key}
	s.byID[c.ID] = c
	s.ids = append(s.ids, c.ID)
	if key != "" {
		s.byKey[key] = c.ID
	}
	if len(s.ids) > maxCharges {
		if old, ok := s.byID[s.ids[0]]; ok && old.key != "" {
			delete(s.byKey, old.key)
		}
		delete(s.byID, s.ids[0])
		s.ids = s.ids[1:]
	}
	s.charges.Inc()
	return c
}

func (s *Service) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID)
}

func (s *Service) post(w http.ResponseWriter, r *http.Request) {
	if s.app.Fault.Active() {
		http.Error(w, "payments unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		Order  string `json:"order"`
		Amount int    `json:"amount"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.Order == "" || req.Amount <= 0 {
		http.Error(w, "need {order, amount>0}", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, s.capture(req.Order, req.Amount, r.Header.Get("Idempotency-Key")))
}

func (s *Service) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	c, ok := s.byID[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
