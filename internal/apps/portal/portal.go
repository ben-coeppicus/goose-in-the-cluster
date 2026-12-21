// Package portal is St. Gander's patient portal: a page that books through
// scheduling and reads records. Its own health never depends on either.
package portal

import (
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

const page = `<!doctype html><title>St. Gander's patient portal</title><h1>St. Gander's Medical Center</h1><p>Book an appointment or read your record. Discretion is our only honk.</p>`

// Mount registers the portal routes; deps names "scheduling" and "records-service".
func Mount(app *appkit.App, deps *appkit.Deps) {
	app.Fault = appkit.Sabotage("")
	app.Mux().HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, page)
	})
	app.Mux().HandleFunc("POST /api/book", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "portal unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
		forward(w, r, app, deps, "scheduling", http.MethodPost, "/appointments", body)
	})
	app.Mux().HandleFunc("GET /api/record/{id}", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "portal unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		forward(w, r, app, deps, "records-service", http.MethodGet, "/patients/"+url.PathEscape(r.PathValue("id")), nil)
	})
	app.SetReady(true)
}

// forward relays to a named dependency; a missing or dead one is a 502 and
// never touches the portal's own readiness.
func forward(w http.ResponseWriter, r *http.Request, app *appkit.App, deps *appkit.Deps, name, method, path string, body []byte) {
	dep, ok := deps.Get(name)
	if !ok {
		app.Log.Error("dependency not configured", "dep", name)
		http.Error(w, name+" is unavailable", http.StatusBadGateway)
		return
	}
	code, resp, err := dep.Do(r.Context(), method, path, body, r)
	if err != nil || code >= 500 {
		http.Error(w, name+" is unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(resp)
}
