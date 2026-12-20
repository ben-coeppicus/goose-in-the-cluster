// Package privacyaudit is privacy-audit: it keeps the last 1000 access events
// reported by records-service and summarises them.
package privacyaudit

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.4.0"

// maxEvents bounds memory: the oldest event is dropped past this many.
const maxEvents = 1000

type event struct {
	Actor    string    `json:"actor"`
	Action   string    `json:"action"`
	Resource string    `json:"resource"`
	At       time.Time `json:"at"`
}

// Mount registers /events, /audit and /summary.
func Mount(app *appkit.App) {
	app.Fault = appkit.Sabotage("")
	var mu sync.Mutex
	var events []event
	app.Mux().HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) {
		var ev event
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&ev); err != nil || ev.Action == "" {
			http.Error(w, "need {actor, action, resource}", http.StatusBadRequest)
			return
		}
		if ev.At.IsZero() {
			ev.At = time.Now().UTC()
		}
		mu.Lock()
		events = append(events, ev)
		if len(events) > maxEvents {
			events = events[len(events)-maxEvents:]
		}
		mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
	})
	app.Mux().HandleFunc("GET /audit", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		out := append([]event(nil), events...)
		mu.Unlock()
		writeJSON(w, out)
	})
	app.Mux().HandleFunc("GET /summary", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		by := map[string]int{}
		for _, e := range events {
			by[e.Action]++
		}
		total := len(events)
		mu.Unlock()
		writeJSON(w, map[string]any{"total": total, "byAction": by})
	})
	app.SetReady(true)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
