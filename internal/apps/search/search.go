// Package search is Honkart's supporting search service: a fixed catalog with
// stock levels that cart and storefront query.
package search

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

type item struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	Stock int    `json:"stock"`
}

var catalog = []item{
	{"goose-egg", "Golden Goose Egg", 4200, 5},
	{"honk-horn", "Honk Horn", 1999, 40},
	{"feather-duster", "Feather Duster", 799, 120},
}

// Mount registers the search routes and wires sabotage into readiness.
func Mount(app *appkit.App) {
	app.Fault = appkit.Sabotage("")
	queries := prometheus.NewCounter(prometheus.CounterOpts{Name: "search_queries_total", Help: "Catalog searches."})
	app.Registry().MustRegister(queries)
	app.Mux().HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "search index unavailable", http.StatusServiceUnavailable)
			return
		}
		queries.Inc()
		q := strings.ToLower(r.URL.Query().Get("q"))
		out := []item{}
		for _, it := range catalog {
			if q == "" || strings.Contains(strings.ToLower(it.SKU+" "+it.Name), q) {
				out = append(out, it)
			}
		}
		writeJSON(w, http.StatusOK, out)
	})
	app.Mux().HandleFunc("GET /stock/{sku}", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "search index unavailable", http.StatusServiceUnavailable)
			return
		}
		for _, it := range catalog {
			if it.SKU == r.PathValue("sku") {
				writeJSON(w, http.StatusOK, it)
				return
			}
		}
		http.NotFound(w, r)
	})
	app.SetReady(true)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
