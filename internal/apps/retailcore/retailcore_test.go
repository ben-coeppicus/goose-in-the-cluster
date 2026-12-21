package retailcore

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

type calls struct {
	mu   sync.Mutex
	seen []string
}

func (c *calls) add(s string) { c.mu.Lock(); c.seen = append(c.seen, s); c.mu.Unlock() }
func (c *calls) list() string { c.mu.Lock(); defer c.mu.Unlock(); return strings.Join(c.seen, ",") }

func upstream(t *testing.T, name string, c *calls, status int) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.add(name + " " + r.URL.Path)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"id":"x"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func mount(t *testing.T, logistics, ledger string) (*appkit.App, *Service) {
	t.Helper()
	app := appkit.New("retail-core", Version)
	deps, err := app.Deps("logistics-api=" + logistics + ",finance-ledger=" + ledger)
	if err != nil {
		t.Fatal(err)
	}
	return app, Mount(app, deps)
}

func TestOrderShipsThenBooks(t *testing.T) {
	var c calls
	l, f := upstream(t, "logistics", &c, 201), upstream(t, "ledger", &c, 201)
	app, s := mount(t, l.URL, f.URL)
	rec := do(app, "POST", "/orders", `{"sku":"goose-egg","qty":2}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("order: %d %s", rec.Code, rec.Body)
	}
	if got := c.list(); got != "logistics /shipments,ledger /entries" {
		t.Fatalf("call order %q: shipment must come before the ledger entry", got)
	}
	if s.len() != 1 {
		t.Fatalf("stored %d orders", s.len())
	}
}

func TestLogisticsDownNeverTouchesTheLedgerOrStoresAnOrder(t *testing.T) {
	var c calls
	f := upstream(t, "ledger", &c, 201)
	app, s := mount(t, "http://127.0.0.1:1", f.URL)
	if rec := do(app, "POST", "/orders", `{"sku":"goose-egg","qty":1}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
	if c.list() != "" || s.len() != 0 {
		t.Fatalf("ledger calls %q, orders %d: want none", c.list(), s.len())
	}
}

func TestLedgerDownStoresNoOrder(t *testing.T) {
	var c calls
	l := upstream(t, "logistics", &c, 201)
	app, s := mount(t, l.URL, "http://127.0.0.1:1")
	if rec := do(app, "POST", "/orders", `{"sku":"goose-egg","qty":1}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
	if s.len() != 0 {
		t.Fatalf("an unbooked order was stored (%d)", s.len())
	}
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatalf("readiness must not depend on the divisions: %d", rec.Code)
	}
}

func TestOrderValidationAndBounds(t *testing.T) {
	var c calls
	l, f := upstream(t, "logistics", &c, 201), upstream(t, "ledger", &c, 201)
	app, s := mount(t, l.URL, f.URL)
	for _, b := range []string{`{"sku":"mystery","qty":1}`, `{"sku":"goose-egg","qty":0}`, `x`} {
		if rec := do(app, "POST", "/orders", b); rec.Code != 400 {
			t.Errorf("%q: %d", b, rec.Code)
		}
	}
	for i := 0; i < maxOrders+10; i++ {
		s.store(order{ID: s.reserveID(), SKU: "goose-egg", Qty: 1})
	}
	if s.len() != maxOrders {
		t.Fatalf("holds %d, want %d", s.len(), maxOrders)
	}
}

func TestRetailSabotageRefusesTraffic(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app, _ := mount(t, "http://127.0.0.1:1", "http://127.0.0.1:1")
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "POST", "/orders", `{"sku":"goose-egg","qty":1}`); rec.Code != 503 {
		t.Fatalf("order %d", rec.Code)
	}
}

// The shipment must reference the retail order, so a package can be traced back.
func TestShipmentReferencesTheRetailOrder(t *testing.T) {
	var body atomic.Value
	l := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body.Store(string(b))
		w.WriteHeader(201)
	}))
	defer l.Close()
	var c calls
	f := upstream(t, "ledger", &c, 201)
	app, _ := mount(t, l.URL, f.URL)
	rec := do(app, "POST", "/orders", `{"sku":"honk-horn","qty":1}`)
	var o struct{ ID string }
	_ = json.Unmarshal(rec.Body.Bytes(), &o)
	if rec.Code != 201 || o.ID == "" || !strings.Contains(body.Load().(string), `"order":"`+o.ID+`"`) {
		t.Fatalf("order %q, shipment body %v", o.ID, body.Load())
	}
}
