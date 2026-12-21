package mediastream

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func mount(t *testing.T, logisticsURL string) *appkit.App {
	t.Helper()
	app := appkit.New("media-stream", Version)
	deps, err := app.Deps("logistics-api=" + logisticsURL)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	return app
}

func TestStreamServesBoundedBytesForAKnownShipment(t *testing.T) {
	lg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/shipments/sh-1" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"id":"sh-1"}`))
	}))
	defer lg.Close()
	app := mount(t, lg.URL)
	if rec := do(app, "/stream/sh-1?kb=4"); rec.Code != 200 || rec.Body.Len() != 4*1024 {
		t.Fatalf("stream: %d, %d bytes", rec.Code, rec.Body.Len())
	}
	if rec := do(app, "/stream/sh-1?kb=999999"); rec.Body.Len() > 1<<20 {
		t.Fatalf("stream exceeded its 1 MiB cap: %d", rec.Body.Len())
	}
	if rec := do(app, "/stream/nope"); rec.Code != 404 {
		t.Fatalf("unknown shipment: %d", rec.Code)
	}
}

func TestStreamIs502WhenLogisticsIsDownButStaysReady(t *testing.T) {
	app := mount(t, "http://127.0.0.1:1")
	if rec := do(app, "/stream/sh-1"); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
	if rec := do(app, "/healthz"); rec.Code != 200 {
		t.Fatalf("healthz %d", rec.Code)
	}
}

func TestSlowStartDelaysReadinessButIsBounded(t *testing.T) {
	t.Setenv("GOOSE_SLOW_MS", "300")
	app := mount(t, "http://127.0.0.1:1")
	if rec := do(app, "/healthz"); rec.Code != 503 {
		t.Fatalf("must not be ready during a slow start: %d", rec.Code)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if do(app, "/healthz").Code == 200 {
			goto ready
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("never became ready")
ready:
	if got := slowStart("999999"); got != 5*time.Second {
		t.Fatalf("slow start cap: %s", got)
	}
	if got := slowStart("junk"); got != 0 {
		t.Fatalf("junk must mean no delay: %s", got)
	}
}

func TestStreamSabotageRefusesTraffic(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := mount(t, "http://127.0.0.1:1")
	if rec := do(app, "/healthz"); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "/stream/sh-1"); rec.Code != 503 {
		t.Fatalf("stream %d", rec.Code)
	}
}

func TestManifestListsTheShipmentsLogisticsHolds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/shipments" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`[{"id":"sh-9"},{"id":"sh-8"}]`))
	}))
	defer srv.Close()
	rec := do(mount(t, srv.URL), "/manifest")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "sh-9") || strings.Contains(rec.Body.String(), "sh-1\"") {
		t.Fatalf("manifest: %d %s", rec.Code, rec.Body)
	}
}

func TestManifestIsEmptyWhenNothingHasShippedAnd502WhenLogisticsIsDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`[]`)) }))
	defer srv.Close()
	if rec := do(mount(t, srv.URL), "/manifest"); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"streams":[]`) {
		t.Fatalf("empty: %d %s", rec.Code, rec.Body)
	}
	if rec := do(mount(t, "http://127.0.0.1:1"), "/manifest"); rec.Code != http.StatusBadGateway {
		t.Fatalf("down: %d, want 502", rec.Code)
	}
}
