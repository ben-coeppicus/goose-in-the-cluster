package cart

import (
	"bytes"
	"encoding/json"
	"log/slog"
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

// fakeSearch answers /stock/{sku} like the real search service.
func fakeSearch(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stock/goose-egg":
			_, _ = w.Write([]byte(`{"sku":"goose-egg","name":"Golden Goose Egg","price":4200,"stock":5}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func mount(t *testing.T, searchURL string) (*appkit.App, *bytes.Buffer) {
	t.Helper()
	app := appkit.New("cart", Version)
	var buf bytes.Buffer
	app.Log = slog.New(slog.NewTextHandler(&buf, nil))
	deps, err := app.Deps("search=" + searchURL)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	return app, &buf
}

func TestCartAddsAndTotals(t *testing.T) {
	app, _ := mount(t, fakeSearch(t).URL)
	if rec := do(app, "POST", "/carts/c1/items", `{"sku":"goose-egg","qty":2}`); rec.Code != http.StatusCreated {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	var c struct {
		Items []struct {
			SKU   string
			Qty   int
			Price int
		}
		Total int
	}
	rec := do(app, "GET", "/carts/c1", "")
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &c) != nil || len(c.Items) != 1 || c.Total != 8400 {
		t.Fatalf("cart: %d %s", rec.Code, rec.Body)
	}
	if rec := do(app, "GET", "/carts/none", ""); rec.Code != 404 {
		t.Fatalf("unknown cart: %d", rec.Code)
	}
}

func TestCartRejectsUnknownSkuOversellAndBadInput(t *testing.T) {
	app, _ := mount(t, fakeSearch(t).URL)
	if rec := do(app, "POST", "/carts/c1/items", `{"sku":"nope","qty":1}`); rec.Code != 404 {
		t.Fatalf("unknown sku: %d", rec.Code)
	}
	if rec := do(app, "POST", "/carts/c1/items", `{"sku":"goose-egg","qty":6}`); rec.Code != 409 {
		t.Fatalf("oversell: %d", rec.Code)
	}
	for _, b := range []string{`{"sku":"goose-egg","qty":0}`, `{"sku":"","qty":1}`, `x`} {
		if rec := do(app, "POST", "/carts/c1/items", b); rec.Code != 400 {
			t.Errorf("%q: %d", b, rec.Code)
		}
	}
}

func TestCartReturns502WhenSearchIsDown(t *testing.T) {
	app, logs := mount(t, "http://127.0.0.1:1")
	if rec := do(app, "POST", "/carts/c1/items", `{"sku":"goose-egg","qty":1}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
	if !strings.Contains(logs.String(), "dep=search") {
		t.Fatalf("log must name the dep: %s", logs)
	}
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatalf("readiness must not depend on search: %d", rec.Code)
	}
}

func TestCartCapEvictsOldest(t *testing.T) {
	st := newStore()
	for i := 0; i < maxCarts+10; i++ {
		st.add(cartID(i), line{SKU: "x", Qty: 1, Price: 1})
	}
	if n := st.len(); n != maxCarts {
		t.Fatalf("store holds %d carts, want %d", n, maxCarts)
	}
	if _, ok := st.get(cartID(0)); ok {
		t.Fatal("oldest cart should have been evicted")
	}
}

func TestCartSabotageRefusesTraffic(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app, _ := mount(t, fakeSearch(t).URL)
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "POST", "/carts/c1/items", `{"sku":"goose-egg","qty":1}`); rec.Code != 503 {
		t.Fatalf("add %d", rec.Code)
	}
}

func TestCartLinesPerCartAreCapped(t *testing.T) {
	app, _ := mount(t, fakeSearch(t).URL)
	var last int
	for i := 0; i < maxLines+5; i++ {
		last = do(app, "POST", "/carts/big/items", `{"sku":"goose-egg","qty":1}`).Code
	}
	if last != http.StatusConflict {
		t.Fatalf("a full cart answered %d, want 409", last)
	}
	rec := do(app, "GET", "/carts/big", "")
	var got struct{ Items []any }
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if len(got.Items) != maxLines {
		t.Fatalf("cart holds %d lines, cap is %d", len(got.Items), maxLines)
	}
}

// The SKU is user input: it is one path segment of the stock lookup, never a
// way to reshape the request to search.
func TestCartEscapesTheSKUInTheStockPath(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.RawQuery + "|" + r.URL.EscapedPath()
		http.NotFound(w, r)
	}))
	defer srv.Close()
	app, _ := mount(t, srv.URL)
	do(app, "POST", "/carts/c1/items", `{"sku":"x?admin=1/../search","qty":1}`)
	if strings.HasPrefix(got, "admin=1") || !strings.HasPrefix(got, "|/stock/x%3Fadmin=1%2F..%2Fsearch") {
		t.Fatalf("search saw %q", got)
	}
}
