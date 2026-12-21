// Package cart is Honkart's cart service. It validates every line against
// search (stock and price), so a dead search shows up as a 502 here.
package cart

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

const (
	maxCarts = 1000
	// maxLines bounds one cart, so repeated adds to a single id cannot grow a pod without limit.
	maxLines = 50
)

type line struct {
	SKU   string `json:"sku"`
	Qty   int    `json:"qty"`
	Price int    `json:"price"`
}

type store struct {
	mu    sync.Mutex
	carts map[string][]line
	order []string
}

func newStore() *store { return &store{carts: map[string][]line{}} }

func cartID(i int) string { return "c" + strconv.Itoa(i) }

// add appends a line; a cart already at maxLines refuses more (false).
func (s *store) add(id string, l line) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.carts[id]) >= maxLines {
		return false
	}
	if _, ok := s.carts[id]; !ok {
		s.order = append(s.order, id)
		if len(s.order) > maxCarts {
			delete(s.carts, s.order[0])
			s.order = s.order[1:]
		}
	}
	s.carts[id] = append(s.carts[id], l)
	return true
}

func (s *store) get(id string) ([]line, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.carts[id]
	return append([]line(nil), l...), ok
}

func (s *store) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.carts)
}

// Mount registers the cart routes; deps must name "search" for adds to work.
func Mount(app *appkit.App, deps *appkit.Deps) {
	app.Fault = appkit.Sabotage("")
	st := newStore()
	added := prometheus.NewCounter(prometheus.CounterOpts{Name: "cart_items_added_total", Help: "Lines added to carts."})
	app.Registry().MustRegister(added)
	app.Mux().HandleFunc("POST /carts/{id}/items", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "cart unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		var req struct {
			SKU string `json:"sku"`
			Qty int    `json:"qty"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.SKU == "" || req.Qty <= 0 {
			http.Error(w, "need {sku, qty>0}", http.StatusBadRequest)
			return
		}
		dep, ok := deps.Get("search")
		if !ok {
			http.Error(w, "search is not configured", http.StatusBadGateway)
			return
		}
		code, body, err := dep.Do(r.Context(), http.MethodGet, "/stock/"+url.PathEscape(req.SKU), nil, r)
		switch {
		case err != nil || code >= 500:
			http.Error(w, "search is unavailable", http.StatusBadGateway)
			return
		case code == http.StatusNotFound:
			http.NotFound(w, r)
			return
		}
		var it struct{ Price, Stock int }
		if json.Unmarshal(body, &it) != nil {
			http.Error(w, "search returned garbage", http.StatusBadGateway)
			return
		}
		if req.Qty > it.Stock {
			http.Error(w, "not enough stock", http.StatusConflict)
			return
		}
		if !st.add(r.PathValue("id"), line{SKU: req.SKU, Qty: req.Qty, Price: it.Price}) {
			http.Error(w, "cart is full", http.StatusConflict)
			return
		}
		added.Inc()
		w.WriteHeader(http.StatusCreated)
	})
	app.Mux().HandleFunc("GET /carts/{id}", func(w http.ResponseWriter, r *http.Request) {
		lines, ok := st.get(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		total := 0
		for _, l := range lines {
			total += l.Qty * l.Price
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": lines, "total": total})
	})
	app.SetReady(true)
}
