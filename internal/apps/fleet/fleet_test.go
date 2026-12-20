package fleet

import (
	"encoding/json"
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

func TestRegistryIsSeededAndSupportsCRUD(t *testing.T) {
	app := appkit.New("fleet-registry", Version)
	Mount(app)
	var list []map[string]any
	if err := json.Unmarshal(call(app, "GET", "/devices", "").Body.Bytes(), &list); err != nil || len(list) != 50 {
		t.Fatalf("want 50 seeded devices, got %d (%v)", len(list), err)
	}
	rec := call(app, "POST", "/devices", `{"name":"press-9","model":"FP-2"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST: %d %s", rec.Code, rec.Body)
	}
	var created struct{ ID string }
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if got := call(app, "GET", "/devices/"+created.ID, ""); got.Code != 200 {
		t.Fatalf("GET new device: %d", got.Code)
	}
	if got := call(app, "GET", "/devices/none", ""); got.Code != 404 {
		t.Fatalf("GET unknown: %d", got.Code)
	}
	if got := call(app, "POST", "/devices", `{"name":""}`); got.Code != 400 {
		t.Fatalf("empty name: %d", got.Code)
	}
	if body := call(app, "GET", "/metrics", "").Body.String(); !strings.Contains(body, "fleet_devices 51") {
		t.Fatalf("fleet_devices gauge missing:\n%s", body)
	}
}

func TestFleetSabotageFailsReadiness(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("fleet-registry", Version)
	Mount(app)
	if rec := call(app, "GET", "/healthz", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("healthz %d, want 503", rec.Code)
	}
}
