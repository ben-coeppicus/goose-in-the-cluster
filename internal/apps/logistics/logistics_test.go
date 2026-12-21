package logistics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestShipmentCreatedAndFetched(t *testing.T) {
	app := appkit.New("logistics-api", Version)
	Mount(app)
	rec := do(app, "POST", "/shipments", `{"order":"o-1","dest":"Pond Street 4"}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"id":"sh-1"`) {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	if got := do(app, "GET", "/shipments/sh-1", ""); got.Code != 200 {
		t.Fatalf("get: %d", got.Code)
	}
	if got := do(app, "GET", "/shipments/nope", ""); got.Code != 404 {
		t.Fatalf("unknown: %d", got.Code)
	}
}

func TestShipmentRejectsBadInput(t *testing.T) {
	app := appkit.New("logistics-api", Version)
	Mount(app)
	for _, b := range []string{`{"order":"","dest":"x"}`, `{"order":"o","dest":""}`, `x`} {
		if rec := do(app, "POST", "/shipments", b); rec.Code != 400 {
			t.Errorf("%q: %d", b, rec.Code)
		}
	}
}

func TestShipmentStoreIsBounded(t *testing.T) {
	app := appkit.New("logistics-api", Version)
	s := Mount(app)
	for i := 0; i < maxShipments+30; i++ {
		s.create("o", "d")
	}
	if n := s.len(); n != maxShipments {
		t.Fatalf("holds %d, want %d", n, maxShipments)
	}
}

func TestLogisticsSabotageRefusesTraffic(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("logistics-api", Version)
	Mount(app)
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "POST", "/shipments", `{"order":"o","dest":"d"}`); rec.Code != 503 {
		t.Fatalf("create %d", rec.Code)
	}
}
