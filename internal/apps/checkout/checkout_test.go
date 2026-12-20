package checkout

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(t *testing.T, app *appkit.App, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestCheckoutCreatesAndFetchesOrder(t *testing.T) {
	app := appkit.New("checkout", Version)
	Mount(app)
	rec := do(t, app, http.MethodPost, "/orders", `{"sku":"goose-egg","qty":2}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /orders: %d %s", rec.Code, rec.Body)
	}
	var created struct{ ID string }
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.ID == "" {
		t.Fatalf("no id in %s (%v)", rec.Body, err)
	}
	if got := do(t, app, http.MethodGet, "/orders/"+created.ID, ""); got.Code != http.StatusOK {
		t.Fatalf("GET order: %d", got.Code)
	}
	if got := do(t, app, http.MethodGet, "/orders/nope", ""); got.Code != http.StatusNotFound {
		t.Fatalf("GET unknown order: %d", got.Code)
	}
	if body := do(t, app, http.MethodGet, "/metrics", "").Body.String(); !strings.Contains(body, "checkout_orders_total 1") {
		t.Fatalf("orders counter missing:\n%s", body)
	}
}

func TestCheckoutRejectsBadQty(t *testing.T) {
	app := appkit.New("checkout", Version)
	Mount(app)
	for _, body := range []string{`{"sku":"x","qty":0}`, `{"sku":"","qty":1}`, `not json`} {
		if rec := do(t, app, http.MethodPost, "/orders", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%q: got %d, want 400", body, rec.Code)
		}
	}
}

func TestCheckoutSabotageFailsReadinessAndRefusesOrders(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("checkout", Version)
	Mount(app)
	if rec := do(t, app, http.MethodGet, "/healthz", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("healthz %d, want 503", rec.Code)
	}
	if rec := do(t, app, http.MethodPost, "/orders", `{"sku":"x","qty":1}`); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("orders %d, want 503", rec.Code)
	}
}

func TestCheckoutOrderStoreIsBounded(t *testing.T) {
	app := appkit.New("checkout", Version)
	s := Mount(app)
	for i := 0; i < maxOrders+50; i++ {
		s.create(order{SKU: "x", Qty: 1})
	}
	if n := s.len(); n != maxOrders {
		t.Fatalf("store holds %d orders, want cap %d", n, maxOrders)
	}
}
