package factorydash

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func mount(t *testing.T, spec string) *appkit.App {
	t.Helper()
	app := appkit.New("factory-dashboard", Version)
	deps, err := app.Deps(spec)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	return app
}

func TestFloorAggregatesTheFleet(t *testing.T) {
	reg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/devices" {
			t.Errorf("registry path %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`[{"id":"a","firmware":"2.0"},{"id":"b","firmware":"2.0"},{"id":"c"}]`))
	}))
	defer reg.Close()
	app := mount(t, "fleet-registry="+reg.URL)
	var f struct {
		Devices    int
		ByFirmware map[string]int
		NoFirmware int
	}
	rec := do(app, "/api/floor")
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &f) != nil || f.Devices != 3 || f.ByFirmware["2.0"] != 2 || f.NoFirmware != 1 {
		t.Fatalf("floor: %d %s", rec.Code, rec.Body)
	}
}

func TestFloorFailsSoftWhenRegistryIsDown(t *testing.T) {
	app := mount(t, "fleet-registry=http://127.0.0.1:1")
	rec := do(app, "/api/floor")
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "fleet-registry unavailable") {
		t.Fatalf("floor: %d %s", rec.Code, rec.Body)
	}
	if rec := do(app, "/healthz"); rec.Code != 200 {
		t.Fatalf("healthz must not depend on the registry: %d", rec.Code)
	}
	if rec := do(app, "/"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Featherworks") {
		t.Fatalf("page: %d", rec.Code)
	}
}

func TestFloorWithoutDepIs502(t *testing.T) {
	if rec := do(mount(t, ""), "/api/floor"); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestDashboardSabotageFailsReadiness(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := mount(t, "")
	if rec := do(app, "/healthz"); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "/api/floor"); rec.Code != 503 {
		t.Fatalf("floor %d", rec.Code)
	}
}
