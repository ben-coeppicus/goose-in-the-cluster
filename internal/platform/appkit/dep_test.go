package appkit

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newDeps(t *testing.T, spec string) (*App, *Deps, *bytes.Buffer) {
	t.Helper()
	app := New("caller", "0.0.0")
	var buf bytes.Buffer
	app.Log = slog.New(slog.NewTextHandler(&buf, nil))
	d, err := app.Deps(spec)
	if err != nil {
		t.Fatalf("Deps(%q): %v", spec, err)
	}
	return app, d, &buf
}

func TestParseDepsRejectsMalformed(t *testing.T) {
	for _, bad := range []string{"cart", "=http://x", "a=http://x,a=http://y", "a=not a url", "a=/relative"} {
		if _, err := ParseDeps(bad); err == nil {
			t.Errorf("ParseDeps(%q): want error", bad)
		}
	}
	got, err := ParseDeps("")
	if err != nil || len(got) != 0 {
		t.Fatalf("empty spec: %v %v", got, err)
	}
	got, err = ParseDeps("cart=http://cart:8080, search=http://search")
	if err != nil || got["cart"] != "http://cart:8080" || got["search"] != "http://search" {
		t.Fatalf("valid spec: %v %v", got, err)
	}
}

func TestDoPropagatesTraceparent(t *testing.T) {
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("traceparent")
	}))
	defer srv.Close()
	_, d, _ := newDeps(t, "cart="+srv.URL)
	dep, ok := d.Get("cart")
	if !ok {
		t.Fatal("cart dep missing")
	}
	in := httptest.NewRequest("GET", "/", nil)
	in.Header.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	if _, _, err := dep.Do(context.Background(), "GET", "/x", nil, in); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(seen, "00-0af7651916cd43dd8448eb211c80319c-") || strings.Contains(seen, "b7ad6b7169203331") {
		t.Fatalf("want same trace id, new span id; got %q", seen)
	}
	if _, _, err := dep.Do(context.Background(), "GET", "/x", nil, nil); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^00-[0-9a-f]{32}-[0-9a-f]{16}-01$`).MatchString(seen) {
		t.Fatalf("generated traceparent invalid: %q", seen)
	}
}

func TestDoTimesOutWithin3s(t *testing.T) {
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
		}
	}))
	defer srv.Close()
	defer close(done)
	_, d, _ := newDeps(t, "slow="+srv.URL)
	dep, _ := d.Get("slow")
	start := time.Now()
	_, _, err := dep.Do(context.Background(), "POST", "/x", []byte("{}"), nil)
	if err == nil {
		t.Fatal("want error")
	}
	if el := time.Since(start); el > 3*time.Second {
		t.Fatalf("took %s", el)
	}
}

func TestDoRetriesGetOnceOn503(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			http.Error(w, "boom", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	_, d, _ := newDeps(t, "a="+srv.URL)
	dep, _ := d.Get("a")
	code, body, err := dep.Do(context.Background(), "GET", "/", nil, nil)
	if err != nil || code != 200 || string(body) != "ok" {
		t.Fatalf("GET: %d %q %v", code, body, err)
	}
	hits.Store(0)
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Error(w, "boom", http.StatusServiceUnavailable)
	}))
	defer srv2.Close()
	_, d2, _ := newDeps(t, "a="+srv2.URL)
	dep2, _ := d2.Get("a")
	code, _, _ = dep2.Do(context.Background(), "POST", "/", []byte("x"), nil)
	if code != 503 || hits.Load() != 1 {
		t.Fatalf("POST must not retry: code %d hits %d", code, hits.Load())
	}
}

func TestSabotagedDepFailsWithoutCalling(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE_CART", "true")
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer srv.Close()
	_, d, _ := newDeps(t, "cart="+srv.URL)
	dep, _ := d.Get("cart")
	_, _, err := dep.Do(context.Background(), "GET", "/", nil, nil)
	if !errors.Is(err, ErrDepSabotaged) || hits.Load() != 0 {
		t.Fatalf("err=%v hits=%d", err, hits.Load())
	}
}

func TestDoCountsRequestsByCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	app, d, _ := newDeps(t, "cart="+srv.URL)
	dep, _ := d.Get("cart")
	if _, _, err := dep.Do(context.Background(), "GET", "/", nil, nil); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	if !strings.Contains(rec.Body.String(), `goose_dep_requests_total{code="200",dep="cart"} 1`) {
		t.Fatalf("metric missing:\n%s", rec.Body)
	}
}

func TestUnreachableLogsDepName(t *testing.T) {
	_, d, buf := newDeps(t, "cart=http://127.0.0.1:1")
	dep, _ := d.Get("cart")
	if _, _, err := dep.Do(context.Background(), "POST", "/", nil, nil); err == nil {
		t.Fatal("want error")
	}
	if !strings.Contains(buf.String(), "dep=cart") || !strings.Contains(buf.String(), "dep unreachable") {
		t.Fatalf("log: %s", buf)
	}
}

func TestNilDepsGetIsSafe(t *testing.T) {
	var d *Deps
	if _, ok := d.Get("x"); ok {
		t.Fatal("nil Deps must have no deps")
	}
}

func TestEnvDepsReadsGooseDeps(t *testing.T) {
	t.Setenv("GOOSE_DEPS", "cart=http://cart:8080")
	d, err := New("x", "0").EnvDeps()
	if err != nil {
		t.Fatal(err)
	}
	if dep, ok := d.Get("cart"); !ok || dep.BaseURL != "http://cart:8080" {
		t.Fatalf("got %+v %v", dep, ok)
	}
	t.Setenv("GOOSE_DEPS", "broken")
	if _, err := New("x", "0").EnvDeps(); err == nil {
		t.Fatal("malformed GOOSE_DEPS must be an error")
	}
}

// A hung dependency must cost one budget, not one per attempt: the GET retry
// shares the 2s deadline.
func TestGetOnAHungDependencyIsBoundedByOneBudget(t *testing.T) {
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
		}
	}))
	defer srv.Close()
	defer close(done)
	_, d, _ := newDeps(t, "slow="+srv.URL)
	dep, _ := d.Get("slow")
	start := time.Now()
	if _, _, err := dep.Do(context.Background(), "GET", "/x", nil, nil); err == nil {
		t.Fatal("want error")
	}
	if el := time.Since(start); el > 2500*time.Millisecond {
		t.Fatalf("a GET against a hung dependency took %s, want about one 2s budget", el)
	}
}

func TestDoStopsWhenTheCallerGoesAway(t *testing.T) {
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
		}
	}))
	defer srv.Close()
	defer close(done)
	_, d, _ := newDeps(t, "slow="+srv.URL)
	dep, _ := d.Get("slow")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _, _ = dep.Do(ctx, "POST", "/x", []byte("{}"), nil)
	if el := time.Since(start); el > time.Second {
		t.Fatalf("the call outlived its caller by %s", el)
	}
}

func TestDoWithSendsExtraHeaders(t *testing.T) {
	var got atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.Store(r.Header.Get("Idempotency-Key"))
	}))
	defer srv.Close()
	_, d, _ := newDeps(t, "pay="+srv.URL)
	dep, _ := d.Get("pay")
	if _, _, err := dep.DoWith(context.Background(), "POST", "/charge", []byte("{}"), nil, http.Header{"Idempotency-Key": {"ord-1"}}); err != nil {
		t.Fatal(err)
	}
	if got.Load() != "ord-1" {
		t.Fatalf("header = %v", got.Load())
	}
}

func TestRequiredDepsMustBeConfiguredDeps(t *testing.T) {
	t.Setenv("GOOSE_DEPS", "a=http://a:8080")
	t.Setenv("GOOSE_DEPS_REQUIRED", "b")
	if _, err := New("x", "0").EnvDeps(); err == nil {
		t.Fatal("a required dependency that is not in GOOSE_DEPS must be a startup error")
	}
}

func TestReadinessFailsWhileARequiredDependencyIsDown(t *testing.T) {
	var up atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
		}
	}))
	defer srv.Close()
	t.Setenv("GOOSE_DEPS", "pay="+srv.URL+",opt="+srv.URL)
	t.Setenv("GOOSE_DEPS_REQUIRED", "pay")
	app := New("caller", "0.0.0")
	if _, err := app.EnvDeps(); err != nil {
		t.Fatal(err)
	}
	app.SetReady(true)
	get := func() (int, string) {
		rec := httptest.NewRecorder()
		app.Mux().ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
		return rec.Code, rec.Body.String()
	}
	if code, body := get(); code != 503 || !strings.Contains(body, "pay") {
		t.Fatalf("required dep down: %d %q, want 503 naming pay", code, body)
	}
	up.Store(true)
	time.Sleep(2200 * time.Millisecond) // probe results are cached briefly
	if code, body := get(); code != 200 {
		t.Fatalf("required dep up: %d %q", code, body)
	}
}

func TestReadinessIgnoresOptionalDependencies(t *testing.T) {
	t.Setenv("GOOSE_DEPS", "opt=http://127.0.0.1:1")
	t.Setenv("GOOSE_DEPS_REQUIRED", "")
	app := New("caller", "0.0.0")
	if _, err := app.EnvDeps(); err != nil {
		t.Fatal(err)
	}
	app.SetReady(true)
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != 200 {
		t.Fatalf("an optional dependency must never fail readiness: %d", rec.Code)
	}
}

func TestClusterURLAcceptsOnlyInClusterTargets(t *testing.T) {
	for _, ok := range []string{"http://localhost:8080", "http://127.0.0.1:9", "http://a.b.svc", "https://a.b.svc.cluster.local/x/"} {
		if _, good := ClusterURL(ok); !good {
			t.Errorf("%q should be allowed", ok)
		}
	}
	for _, bad := range []string{"", "ftp://a.svc", "http://example.com", "http://a.svc.cluster.local.evil.com", "http://u@evil.com", "http://10.0.0.1", "a.svc"} {
		if _, good := ClusterURL(bad); good {
			t.Errorf("%q must be refused", bad)
		}
	}
}
