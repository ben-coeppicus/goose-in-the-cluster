// Package mediastream is GaggleCorp's media-stream: it serves bounded
// synthetic video for a known shipment (a delivery-tracking feed) and can be
// told to start slowly, so readiness lags behind the process.
package mediastream

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml (and the capstone module).
const Version = "3.2.0"

const (
	maxKB        = 1024
	defaultKB    = 64
	maxSlowStart = 5 * time.Second
)

// slowStart parses $GOOSE_SLOW_MS: how long readiness is held back after start.
func slowStart(v string) time.Duration {
	ms, err := strconv.Atoi(v)
	if err != nil || ms <= 0 {
		return 0
	}
	if d := time.Duration(ms) * time.Millisecond; d < maxSlowStart {
		return d
	}
	return maxSlowStart
}

// Mount registers the stream routes; deps names "logistics-api".
func Mount(app *appkit.App, deps *appkit.Deps) {
	app.Fault = appkit.Sabotage("")
	app.Mux().HandleFunc("GET /manifest", func(w http.ResponseWriter, r *http.Request) {
		dep, ok := deps.Get("logistics-api")
		if !ok {
			app.Log.Error("dependency not configured", "dep", "logistics-api")
			http.Error(w, "logistics-api is not configured", http.StatusBadGateway)
			return
		}
		code, body, err := dep.Do(r.Context(), http.MethodGet, "/shipments", nil, r)
		var list []struct {
			ID string `json:"id"`
		}
		if err != nil || code != http.StatusOK || json.Unmarshal(body, &list) != nil {
			http.Error(w, "logistics-api is unavailable", http.StatusBadGateway)
			return
		}
		streams := make([]map[string]string, 0, len(list))
		for _, sh := range list {
			streams = append(streams, map[string]string{"id": sh.ID})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"streams": streams})
	})
	app.Mux().HandleFunc("GET /stream/{id}", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "media-stream unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		dep, ok := deps.Get("logistics-api")
		if !ok {
			app.Log.Error("dependency not configured", "dep", "logistics-api")
			http.Error(w, "logistics-api is not configured", http.StatusBadGateway)
			return
		}
		code, _, err := dep.Do(r.Context(), http.MethodGet, "/shipments/"+url.PathEscape(r.PathValue("id")), nil, r)
		switch {
		case err != nil || code >= 500:
			http.Error(w, "logistics-api is unavailable", http.StatusBadGateway)
			return
		case code == http.StatusNotFound:
			http.NotFound(w, r)
			return
		}
		kb, err := strconv.Atoi(r.URL.Query().Get("kb"))
		if err != nil || kb < 1 {
			kb = defaultKB
		}
		kb = min(kb, maxKB)
		w.Header().Set("Content-Type", "video/mp2t")
		_, _ = w.Write(bytes.Repeat([]byte("honk"), kb*1024/4))
	})
	if d := slowStart(os.Getenv("GOOSE_SLOW_MS")); d > 0 {
		app.Log.Info("slow start: holding readiness back", "for", d.String())
		go func() {
			select {
			case <-time.After(d):
				app.SetReady(true)
			case <-app.Context().Done():
			}
		}()
		return
	}
	app.SetReady(true)
}
