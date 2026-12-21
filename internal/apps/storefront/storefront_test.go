package storefront

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func call(app *appkit.App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestStorefrontServesPageAndCatalog(t *testing.T) {
	app := appkit.New("storefront", Version)
	Mount(app, "http://unused", nil)
	if rec := call(app, "GET", "/", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Honkart") {
		t.Fatalf("page: %d %q", rec.Code, rec.Body)
	}
	if rec := call(app, "GET", "/api/products", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "goose-egg") {
		t.Fatalf("catalog: %d %q", rec.Code, rec.Body)
	}
}

func TestStorefrontForwardsCheckout(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/orders" {
			t.Errorf("upstream path %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"o-1"}`))
	}))
	defer up.Close()
	app := appkit.New("storefront", Version)
	Mount(app, up.URL, nil)
	if rec := call(app, "POST", "/api/checkout", `{"sku":"goose-egg","qty":1}`); rec.Code != http.StatusCreated {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

// A dead checkout must not take the storefront's own readiness down (no cascade).
func TestStorefrontHealthyWhenCheckoutDown(t *testing.T) {
	app := appkit.New("storefront", Version)
	Mount(app, "http://127.0.0.1:1", nil)
	if rec := call(app, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatalf("healthz %d, want 200", rec.Code)
	}
	if rec := call(app, "POST", "/api/checkout", `{"sku":"x","qty":1}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("checkout while down: %d, want 502", rec.Code)
	}
}

// GOOSE_DEPS wins over the legacy CHECKOUT_URL and the call carries a trace id.
func TestStorefrontPrefersCheckoutDep(t *testing.T) {
	var trace string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trace = r.Header.Get("traceparent")
		w.WriteHeader(http.StatusCreated)
	}))
	defer up.Close()
	app := appkit.New("storefront", Version)
	deps, err := app.Deps("checkout=" + up.URL)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, "http://127.0.0.1:1", deps)
	if rec := call(app, "POST", "/api/checkout", `{"sku":"x","qty":1}`); rec.Code != http.StatusCreated {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if trace == "" {
		t.Fatal("no traceparent sent to checkout")
	}
}

func mountWithDeps(t *testing.T, spec string) *appkit.App {
	t.Helper()
	app := appkit.New("storefront", Version)
	deps, err := app.Deps(spec)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, "http://127.0.0.1:1", deps)
	return app
}

func TestStorefrontSearchProxiesAndFailsSoft(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" || r.URL.Query().Get("q") != "horn" {
			t.Errorf("upstream got %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`[{"sku":"honk-horn"}]`))
	}))
	app := mountWithDeps(t, "search="+up.URL)
	if rec := call(app, "GET", "/api/search?q=horn", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "honk-horn") {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	up.Close()
	if rec := call(app, "GET", "/api/search?q=horn", ""); rec.Code != http.StatusBadGateway {
		t.Fatalf("search down: %d, want 502", rec.Code)
	}
	if rec := call(app, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatalf("healthz %d", rec.Code)
	}
}

func TestStorefrontSearchWithoutDepIs502(t *testing.T) {
	app := mountWithDeps(t, "")
	if rec := call(app, "GET", "/api/search?q=x", ""); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestStorefrontProxiesCartAdds(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/carts/c9/items" {
			t.Errorf("upstream got %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer up.Close()
	app := mountWithDeps(t, "cart="+up.URL)
	if rec := call(app, "POST", "/api/cart/c9/items", `{"sku":"honk-horn","qty":1}`); rec.Code != http.StatusCreated {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

// A dependency that answers 5xx is a bad gateway here, like one that is down;
// 4xx answers still pass through unchanged.
func TestStorefrontMapsDependency5xxTo502(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "missing" {
			http.Error(w, "no such thing", http.StatusNotFound)
			return
		}
		http.Error(w, "search unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
	}))
	defer up.Close()
	app := mountWithDeps(t, "search="+up.URL)
	rec := call(app, "GET", "/api/search?q=horn", "")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("upstream 503 came back as %d, want 502", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "GOOSE_SABOTAGE") {
		t.Fatalf("the upstream's internals must not leak: %q", rec.Body)
	}
	if rec := call(app, "GET", "/api/search?q=missing", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("a 404 must pass through, got %d", rec.Code)
	}
}
