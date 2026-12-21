package search

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestSearchFiltersByQuery(t *testing.T) {
	app := appkit.New("search", Version)
	Mount(app)
	var all, some []item
	_ = json.Unmarshal(do(app, "GET", "/search").Body.Bytes(), &all)
	_ = json.Unmarshal(do(app, "GET", "/search?q=HORN").Body.Bytes(), &some)
	if len(all) != 3 || len(some) != 1 || some[0].SKU != "honk-horn" {
		t.Fatalf("all=%v some=%v", all, some)
	}
	if body := do(app, "GET", "/metrics").Body.String(); !strings.Contains(body, "search_queries_total 2") {
		t.Fatalf("query counter missing:\n%s", body)
	}
}

func TestStockKnownAndUnknown(t *testing.T) {
	app := appkit.New("search", Version)
	Mount(app)
	rec := do(app, "GET", "/stock/goose-egg")
	var it item
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &it) != nil || it.Stock <= 0 || it.Price != 4200 {
		t.Fatalf("stock: %d %s", rec.Code, rec.Body)
	}
	if rec := do(app, "GET", "/stock/nope"); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown sku: %d", rec.Code)
	}
}

func TestSearchSabotageFailsReadinessAndQueries(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("search", Version)
	Mount(app)
	if rec := do(app, "GET", "/healthz"); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "GET", "/search?q=x"); rec.Code != 503 {
		t.Fatalf("search %d", rec.Code)
	}
}
