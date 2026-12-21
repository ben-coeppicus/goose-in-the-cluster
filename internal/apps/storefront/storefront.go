// Package storefront is Honkart's frontend: a page, a catalog and a checkout
// proxy. Its own health never depends on checkout (no cascading readiness).
package storefront

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "3.1.0"

const catalog = `[{"sku":"goose-egg","name":"Golden Goose Egg","price":4200},{"sku":"honk-horn","name":"Honk Horn","price":1999},{"sku":"feather-duster","name":"Feather Duster","price":799}]`

const page = `<!doctype html><title>Honkart</title><h1>Honkart</h1><p>Everything a goose could want. Free shipping on honks.</p>`

// Mount registers the storefront routes. checkoutURL is the checkout
// service base URL (e.g. http://checkout.honkart.svc); a "checkout" entry in
// deps (GOOSE_DEPS) takes precedence and adds trace propagation and metrics.
func Mount(app *appkit.App, checkoutURL string, deps *appkit.Deps) {
	client := &http.Client{Timeout: 2 * time.Second}
	mux := app.Mux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, page)
	})
	mux.HandleFunc("GET /api/products", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, catalog)
	})
	mux.HandleFunc("POST /api/checkout", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
		if dep, ok := deps.Get("checkout"); ok {
			code, resp, err := dep.Do(r.Context(), http.MethodPost, "/orders", body, r)
			if err != nil {
				http.Error(w, "checkout is unavailable", http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_, _ = w.Write(resp)
			return
		}
		req, _ := http.NewRequestWithContext(context.WithoutCancel(r.Context()), http.MethodPost, checkoutURL+"/orders", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			app.Log.Error("checkout unreachable", "err", err.Error())
			http.Error(w, "checkout is unavailable", http.StatusBadGateway)
			return
		}
		defer func() { _ = resp.Body.Close() }()
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})
	mux.HandleFunc("GET /api/search", func(w http.ResponseWriter, r *http.Request) {
		forward(w, r, app, deps, "search", http.MethodGet, "/search?"+r.URL.RawQuery, nil)
	})
	mux.HandleFunc("POST /api/cart/{id}/items", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
		forward(w, r, app, deps, "cart", http.MethodPost, "/carts/"+url.PathEscape(r.PathValue("id"))+"/items", body)
	})
	app.SetReady(true)
}

// forward relays a request to a named dependency; a missing or dead
// dependency is a 502 and never touches the storefront's own readiness.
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
