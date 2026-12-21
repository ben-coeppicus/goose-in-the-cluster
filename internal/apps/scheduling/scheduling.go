// Package scheduling is St. Gander's appointment service. Every booking is
// checked against records-service, so a dead records service is a 502 here.
package scheduling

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

// maxAppointments bounds memory: the oldest appointment (and its slot) is dropped past this many.
const maxAppointments = 2000

type appointment struct {
	ID      string `json:"id"`
	Patient string `json:"patient"`
	Slot    string `json:"slot"`
}

type store struct {
	mu    sync.Mutex
	next  int
	byID  map[string]appointment
	slots map[string]string
	order []string
}

func newStore() *store {
	return &store{byID: map[string]appointment{}, slots: map[string]string{}}
}

// book reserves a slot; it reports false when the slot is already taken.
func (s *store) book(patient, slot string) (appointment, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, taken := s.slots[slot]; taken {
		return appointment{}, false
	}
	s.next++
	a := appointment{ID: "a-" + strconv.Itoa(s.next), Patient: patient, Slot: slot}
	s.byID[a.ID] = a
	s.slots[slot] = a.ID
	s.order = append(s.order, a.ID)
	if len(s.order) > maxAppointments {
		old := s.byID[s.order[0]]
		delete(s.byID, old.ID)
		delete(s.slots, old.Slot)
		s.order = s.order[1:]
	}
	return a, true
}

func (s *store) get(id string) (appointment, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.byID[id]
	return a, ok
}

func (s *store) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byID)
}

// Mount registers the scheduling routes; deps must name "records-service".
func Mount(app *appkit.App, deps *appkit.Deps) {
	app.Fault = appkit.Sabotage("")
	st := newStore()
	booked := prometheus.NewCounter(prometheus.CounterOpts{Name: "scheduling_appointments_total", Help: "Appointments booked."})
	app.Registry().MustRegister(booked)
	app.Mux().HandleFunc("POST /appointments", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "scheduling unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		var req struct{ Patient, Slot string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.Patient == "" || req.Slot == "" {
			http.Error(w, "need {patient, slot}", http.StatusBadRequest)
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
		a, ok := st.book(req.Patient, req.Slot)
		if !ok {
			http.Error(w, "slot already booked", http.StatusConflict)
			return
		}
		booked.Inc()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(a)
	})
	app.Mux().HandleFunc("GET /appointments/{id}", func(w http.ResponseWriter, r *http.Request) {
		a, ok := st.get(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(a)
	})
	app.SetReady(true)
}
