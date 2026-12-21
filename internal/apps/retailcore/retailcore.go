// Package retailcore is GaggleCorp's retail-core: it ships an order through
// logistics-api and only then books it in finance-ledger, storing the order
// when both succeeded.
package retailcore

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml (and the capstone module).
const Version = "4.0.0"

// maxOrders bounds memory: the oldest order is dropped past this many.
const maxOrders = 10000

var prices = map[string]int{"goose-egg": 4200, "honk-horn": 1999, "feather-duster": 799}

type order struct {
	ID  string `json:"id"`
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

// Service holds the bounded order book.
type Service struct {
	mu    sync.Mutex
	next  int
	byID  map[string]order
	order []string
}

// Mount registers the retail routes; deps names "logistics-api" and "finance-ledger".
func Mount(app *appkit.App, deps *appkit.Deps) *Service {
	s := &Service{byID: map[string]order{}}
	app.Fault = appkit.Sabotage("")
	orders := prometheus.NewCounter(prometheus.CounterOpts{Name: "retail_orders_total", Help: "Orders shipped and booked."})
	app.Registry().MustRegister(orders)
	app.Mux().HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "retail-core unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		var o order
		price, known := 0, false
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&o); err == nil {
			price, known = prices[o.SKU]
		}
		if !known || o.Qty < 1 {
			http.Error(w, "need {sku (a known one), qty>=1}", http.StatusBadRequest)
			return
		}
		ship, ok := deps.Get("logistics-api")
		if !ok {
			app.Log.Error("dependency not configured", "dep", "logistics-api")
			http.Error(w, "logistics-api is not configured", http.StatusBadGateway)
			return
		}
		o.ID = s.reserveID()
		b, _ := json.Marshal(map[string]string{"order": o.ID, "dest": "Pond Street 4"})
		if code, _, err := ship.Do(r.Context(), http.MethodPost, "/shipments", b, r); err != nil || code != http.StatusCreated {
			http.Error(w, "logistics-api failed", http.StatusBadGateway)
			return
		}
		led, ok := deps.Get("finance-ledger")
		if !ok {
			app.Log.Error("dependency not configured", "dep", "finance-ledger")
			http.Error(w, "finance-ledger is not configured", http.StatusBadGateway)
			return
		}
		b, _ = json.Marshal(map[string]any{"account": "retail", "amount": price * o.Qty})
		if code, _, err := led.Do(r.Context(), http.MethodPost, "/entries", b, r); err != nil || code != http.StatusCreated {
			http.Error(w, "finance-ledger failed", http.StatusBadGateway)
			return
		}
		o = s.store(o)
		orders.Inc()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(o)
	})
	app.SetReady(true)
	return s
}

// reserveID hands out the next order id so the shipment can reference it
// before the order is stored.
func (s *Service) reserveID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	return "ro-" + strconv.Itoa(s.next)
}

func (s *Service) store(o order) order {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID[o.ID] = o
	s.order = append(s.order, o.ID)
	if len(s.order) > maxOrders {
		delete(s.byID, s.order[0])
		s.order = s.order[1:]
	}
	return o
}

func (s *Service) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID)
}
