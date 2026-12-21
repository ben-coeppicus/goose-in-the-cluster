// Package fleet is fleet-registry: Featherworks' device registry, an
// in-memory API seeded with fifty devices.
package fleet

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "2.0.1"

type device struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Model string `json:"model"`
	// Firmware is the installed firmware version; empty until an update lands.
	Firmware string `json:"firmware,omitempty"`
}

type registry struct {
	mu   sync.Mutex
	devs map[string]device
	next int
}

// Mount registers the device routes, wires sabotage into readiness, and seeds fifty devices.
func Mount(app *appkit.App) {
	r := &registry{devs: map[string]device{}}
	models := []string{"FP-1", "FP-2", "LathePro", "Welder-X"}
	for i := 1; i <= 50; i++ {
		r.add(device{Name: fmt.Sprintf("press-%02d", i), Model: models[i%len(models)]})
	}
	app.Fault = appkit.Sabotage("")
	app.Registry().MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{Name: "fleet_devices", Help: "Registered devices."},
		func() float64 { r.mu.Lock(); defer r.mu.Unlock(); return float64(len(r.devs)) }))
	app.Mux().HandleFunc("GET /devices", func(w http.ResponseWriter, _ *http.Request) {
		r.mu.Lock()
		list := make([]device, 0, len(r.devs))
		for _, d := range r.devs {
			list = append(list, d)
		}
		r.mu.Unlock()
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		writeJSON(w, http.StatusOK, list)
	})
	app.Mux().HandleFunc("POST /devices", func(w http.ResponseWriter, req *http.Request) {
		var d device
		if err := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1<<16)).Decode(&d); err != nil || d.Name == "" {
			http.Error(w, "need {name, model}", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusCreated, r.add(d))
	})
	app.Mux().HandleFunc("GET /devices/{id}", func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		d, ok := r.devs[req.PathValue("id")]
		r.mu.Unlock()
		if !ok {
			http.NotFound(w, req)
			return
		}
		writeJSON(w, http.StatusOK, d)
	})
	app.Mux().HandleFunc("PATCH /devices/{id}", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Firmware string `json:"firmware"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1<<16)).Decode(&body); err != nil || body.Firmware == "" {
			http.Error(w, "need {firmware}", http.StatusBadRequest)
			return
		}
		r.mu.Lock()
		d, ok := r.devs[req.PathValue("id")]
		if ok {
			d.Firmware = body.Firmware
			r.devs[d.ID] = d
		}
		r.mu.Unlock()
		if !ok {
			http.NotFound(w, req)
			return
		}
		writeJSON(w, http.StatusOK, d)
	})
	app.SetReady(true)
}

func (r *registry) add(d device) device {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	d.ID = fmt.Sprintf("dev-%04d", r.next)
	r.devs[d.ID] = d
	return d
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
