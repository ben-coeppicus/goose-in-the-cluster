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
