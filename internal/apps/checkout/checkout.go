// Package checkout is Honkart's checkout service ("the one that keeps dying"):
// an in-memory order API that refuses traffic when its config is sabotaged.
package checkout

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "2.4.1"

// maxOrders bounds memory: the oldest order is dropped past this many.
const maxOrders = 10000

type order struct {
	ID  string `json:"id"`
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

// Service holds the bounded in-memory order book.
type Service struct {
	mu     sync.Mutex
	next   int
	byID   map[string]order
	ids    []string
	orders prometheus.Counter
	errs   prometheus.Counter
	app    *appkit.App
}

// Mount registers the checkout routes on app, wires the sabotage flag into
// readiness and marks the app ready.
func Mount(app *appkit.App) *Service {
	s := &Service{byID: map[string]order{}, app: app,
		orders: prometheus.NewCounter(prometheus.CounterOpts{Name: "checkout_orders_total", Help: "Orders accepted."}),
		errs:   prometheus.NewCounter(prometheus.CounterOpts{Name: "checkout_order_errors_total", Help: "Orders rejected or failed."}),
	}
	app.Registry().MustRegister(s.orders, s.errs)
	app.Fault = appkit.Sabotage("")
	app.Mux().HandleFunc("POST /orders", s.post)
	app.Mux().HandleFunc("GET /orders/{id}", s.get)
	app.SetReady(true)
	return s
}

func (s *Service) create(o order) order {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	o.ID = "o-" + strconv.Itoa(s.next)
	s.byID[o.ID] = o
	s.ids = append(s.ids, o.ID)
	if len(s.ids) > maxOrders {
		delete(s.byID, s.ids[0])
		s.ids = s.ids[1:]
	}
	return o
}

func (s *Service) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID)
}

func (s *Service) post(w http.ResponseWriter, r *http.Request) {
	if s.app.Fault.Active() {
		s.errs.Inc()
		http.Error(w, "checkout unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
		return
	}
	var o order
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&o); err != nil || o.SKU == "" || o.Qty < 1 {
		s.errs.Inc()
		http.Error(w, "need {sku, qty>=1}", http.StatusBadRequest)
		return
	}
	o = s.create(o)
	s.orders.Inc()
	s.app.Log.Info("order accepted", "id", o.ID, "sku", o.SKU, "qty", o.Qty)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(o)
}

func (s *Service) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	o, ok := s.byID[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(o)
}
