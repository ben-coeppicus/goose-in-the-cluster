// Package billing is St. Gander's billing service. Invoices are checked
// against records-service, and every access is reported best-effort to
// privacy-audit, like records does.
package billing

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

// maxInvoices bounds memory: the oldest invoice is dropped past this many.
const maxInvoices = 5000

type invoice struct {
	ID      string `json:"id"`
	Patient string `json:"patient"`
	Amount  int    `json:"amount"`
}

type store struct {
	mu    sync.Mutex
	next  int
	byID  map[string]invoice
	order []string
}

func newStore() *store { return &store{byID: map[string]invoice{}} }

func (s *store) create(patient string, amount int) invoice {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	inv := invoice{ID: "inv-" + strconv.Itoa(s.next), Patient: patient, Amount: amount}
	s.byID[inv.ID] = inv
	s.order = append(s.order, inv.ID)
	if len(s.order) > maxInvoices {
		delete(s.byID, s.order[0])
		s.order = s.order[1:]
	}
	return inv
}

func (s *store) get(id string) (invoice, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inv, ok := s.byID[id]
	return inv, ok
}

func (s *store) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID)
}

type event struct {
	Actor    string    `json:"actor"`
	Action   string    `json:"action"`
	Resource string    `json:"resource"`
	At       time.Time `json:"at"`
}

// Mount registers the billing routes; deps names "records-service" and,
// optionally, "privacy-audit".
func Mount(app *appkit.App, deps *appkit.Deps) {
	app.Fault = appkit.Sabotage("")
	st := newStore()
	created := prometheus.NewCounter(prometheus.CounterOpts{Name: "billing_invoices_total", Help: "Invoices created."})
	app.Registry().MustRegister(created)
	audit := make(chan event, 256)
	if dep, ok := deps.Get("privacy-audit"); ok {
		go func() {
			for {
				select {
				case <-app.Context().Done():
					return
				case ev := <-audit:
					b, _ := json.Marshal(ev)
					_, _, _ = dep.Do(app.Context(), http.MethodPost, "/events", b, nil)
				}
			}
		}()
	}
	report := func(r *http.Request, action string) {
		select {
		case audit <- event{Actor: "billing", Action: action, Resource: r.URL.Path, At: time.Now().UTC()}:
		default: // reporter is behind or absent: never block a billing request
		}
	}
	app.Mux().HandleFunc("POST /invoices", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "billing unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		var req struct {
			Patient string `json:"patient"`
			Amount  int    `json:"amount"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.Patient == "" || req.Amount <= 0 {
			http.Error(w, "need {patient, amount>0}", http.StatusBadRequest)
			return
		}
		dep, ok := deps.Get("records-service")
		if !ok {
			app.Log.Error("dependency not configured", "dep", "records-service")
			http.Error(w, "records-service is not configured", http.StatusBadGateway)
			return
		}
		code, _, err := dep.Do(r.Context(), http.MethodGet, "/patients/"+url.PathEscape(req.Patient), nil, r)
		switch {
		case err != nil || code >= 500:
			http.Error(w, "records-service is unavailable", http.StatusBadGateway)
			return
		case code == http.StatusNotFound:
			http.Error(w, "unknown patient", http.StatusNotFound)
			return
		}
		inv := st.create(req.Patient, req.Amount)
		created.Inc()
		report(r, "create")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(inv)
	})
	app.Mux().HandleFunc("GET /invoices/{id}", func(w http.ResponseWriter, r *http.Request) {
		inv, ok := st.get(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		report(r, "read")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(inv)
	})
	app.SetReady(true)
}
