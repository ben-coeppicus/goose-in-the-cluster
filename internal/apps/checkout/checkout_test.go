package checkout

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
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
	Mount(app, nil)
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
	Mount(app, nil)
	for _, body := range []string{`{"sku":"x","qty":0}`, `{"sku":"","qty":1}`, `not json`} {
		if rec := do(t, app, http.MethodPost, "/orders", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%q: got %d, want 400", body, rec.Code)
		}
	}
}

func TestCheckoutSabotageFailsReadinessAndRefusesOrders(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("checkout", Version)
	Mount(app, nil)
	if rec := do(t, app, http.MethodGet, "/healthz", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("healthz %d, want 503", rec.Code)
	}
	if rec := do(t, app, http.MethodPost, "/orders", `{"sku":"x","qty":1}`); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("orders %d, want 503", rec.Code)
	}
}

func TestCheckoutOrderStoreIsBounded(t *testing.T) {
	app := appkit.New("checkout", Version)
	s := Mount(app, nil)
	for i := 0; i < maxOrders+50; i++ {
		s.create(order{SKU: "x", Qty: 1})
	}
	if n := s.len(); n != maxOrders {
		t.Fatalf("store holds %d orders, want cap %d", n, maxOrders)
	}
}

func mountWithPayments(t *testing.T, payURL string) *appkit.App {
	t.Helper()
	app := appkit.New("checkout", Version)
	deps, err := app.Deps("payments=" + payURL)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	return app
}

func TestCheckoutChargesPayments(t *testing.T) {
	var amount atomic.Int64
	pay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Order  string
			Amount int
		}
		_ = json.NewDecoder(r.Body).Decode(&c)
		if c.Order == "" {
			t.Error("charge carries no order id")
		}
		amount.Store(int64(c.Amount))
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"ch-1","status":"captured"}`))
	}))
	defer pay.Close()
	app := mountWithPayments(t, pay.URL)
	if rec := do(t, app, http.MethodPost, "/orders", `{"sku":"honk-horn","qty":3}`); rec.Code != http.StatusCreated {
		t.Fatalf("order: %d %s", rec.Code, rec.Body)
	}
	if amount.Load() != 3*1999 {
		t.Fatalf("charged %d, want %d", amount.Load(), 3*1999)
	}
}

func TestCheckoutPaymentsDownStoresNothing(t *testing.T) {
	app := appkit.New("checkout", Version)
	deps, _ := app.Deps("payments=http://127.0.0.1:1")
	s := Mount(app, deps)
	if rec := do(t, app, http.MethodPost, "/orders", `{"sku":"honk-horn","qty":1}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d, want 502", rec.Code)
	}
	if s.len() != 0 {
		t.Fatalf("an unpaid order was stored (%d)", s.len())
	}
	if rec := do(t, app, http.MethodGet, "/healthz", ""); rec.Code != 200 {
		t.Fatalf("readiness must not depend on payments: %d", rec.Code)
	}
}

func TestCheckoutWithPaymentsRejectsUnknownSku(t *testing.T) {
	app := mountWithPayments(t, "http://127.0.0.1:1")
	if rec := do(t, app, http.MethodPost, "/orders", `{"sku":"mystery","qty":1}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

func mountDeps(t *testing.T, spec string) *appkit.App {
	t.Helper()
	app := appkit.New("checkout", Version)
	deps, err := app.Deps(spec)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	return app
}

// A payments server that records what it was asked to charge.
func fakePayments(t *testing.T, key, amount *atomic.Value) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Amount int }
		_ = json.NewDecoder(r.Body).Decode(&b)
		key.Store(r.Header.Get("Idempotency-Key"))
		amount.Store(b.Amount)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"ch-1"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCheckoutSendsTheOrderIdAsIdempotencyKey(t *testing.T) {
	var key, amount atomic.Value
	pay := fakePayments(t, &key, &amount)
	app := mountDeps(t, "payments="+pay.URL)
	rec := do(t, app, http.MethodPost, "/orders", `{"sku":"honk-horn","qty":1}`)
	var o struct{ ID string }
	_ = json.Unmarshal(rec.Body.Bytes(), &o)
	if rec.Code != http.StatusCreated || o.ID == "" || key.Load() != o.ID {
		t.Fatalf("status %d, order %q, Idempotency-Key %v", rec.Code, o.ID, key.Load())
	}
}

func TestCheckoutChargesTheCartAndRecordsItsLines(t *testing.T) {
	var key, amount atomic.Value
	pay := fakePayments(t, &key, &amount)
	cart := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/carts/c1" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"sku":"honk-horn","qty":2,"price":1999},{"sku":"goose-egg","qty":1,"price":4200}],"total":8198}`))
	}))
	defer cart.Close()
	app := mountDeps(t, "payments="+pay.URL+",cart="+cart.URL)
	rec := do(t, app, http.MethodPost, "/orders", `{"cart":"c1"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if amount.Load() != 8198 {
		t.Fatalf("charged %v, want the cart total 8198", amount.Load())
	}
	var o struct {
		Cart string
		Qty  int
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &o)
	if o.Cart != "c1" || o.Qty != 3 {
		t.Fatalf("order = %+v", o)
	}
}

func TestCheckoutCartProblems(t *testing.T) {
	cart := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/carts/empty":
			_, _ = w.Write([]byte(`{"items":[],"total":0}`))
		case "/carts/boom":
			http.Error(w, "x", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer cart.Close()
	app := mountDeps(t, "cart="+cart.URL)
	for body, want := range map[string]int{
		`{"cart":"nope"}`:  http.StatusNotFound,
		`{"cart":"empty"}`: http.StatusBadRequest,
		`{"cart":"boom"}`:  http.StatusBadGateway,
	} {
		if rec := do(t, app, http.MethodPost, "/orders", body); rec.Code != want {
			t.Errorf("%s: %d, want %d", body, rec.Code, want)
		}
	}
	if rec := do(t, mountDeps(t, ""), http.MethodPost, "/orders", `{"cart":"c1"}`); rec.Code != http.StatusBadGateway {
		t.Errorf("no cart dep configured: %d, want 502", rec.Code)
	}
	if rec := do(t, app, http.MethodGet, "/healthz", ""); rec.Code != 200 {
		t.Errorf("cart trouble must not fail readiness: %d", rec.Code)
	}
}
