// Package factorydash is Featherworks' factory-floor dashboard: a page and an
// aggregate view built live from fleet-registry. Its own health never depends
// on the registry (no cascading readiness), so a dead registry shows up as a
// 502 on the floor view while the dashboard pod stays Ready.
package factorydash

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

const page = `<!doctype html><title>Featherworks floor</title><h1>Featherworks</h1><p>Every press, every lathe, every honking welder. <a href="/api/floor">Floor status</a></p>`

// Mount registers the dashboard routes; deps must name "fleet-registry" for
// the floor view to work.
func Mount(app *appkit.App, deps *appkit.Deps) {
	app.Fault = appkit.Sabotage("")
	app.Mux().HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, page)
	})
	app.Mux().HandleFunc("GET /api/floor", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "dashboard unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		dep, ok := deps.Get("fleet-registry")
		if !ok {
			app.Log.Error("dependency not configured", "dep", "fleet-registry")
			unavailable(w)
			return
		}
		code, body, err := dep.Do(r.Context(), http.MethodGet, "/devices", nil, r)
		if err != nil || code != http.StatusOK {
			unavailable(w)
			return
		}
		var devs []struct {
			Firmware string `json:"firmware"`
		}
		if json.Unmarshal(body, &devs) != nil {
			unavailable(w)
			return
		}
		by := map[string]int{}
		none := 0
		for _, d := range devs {
			if d.Firmware == "" {
				none++
				continue
			}
			by[d.Firmware]++
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"devices": len(devs), "byFirmware": by, "noFirmware": none})
	})
	app.SetReady(true)
}

func unavailable(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_, _ = fmt.Fprint(w, `{"devices":null,"error":"fleet-registry unavailable"}`)
}
