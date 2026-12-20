package privacyaudit

import (
	"encoding/json"
	"fmt"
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

func TestAuditStoresAndBoundsEvents(t *testing.T) {
	app := appkit.New("privacy-audit", Version)
	Mount(app)
	for i := 0; i < maxEvents+100; i++ {
		body := fmt.Sprintf(`{"actor":"a","action":"read","resource":"/patients/p-%04d"}`, i)
		if rec := call(app, "POST", "/events", body); rec.Code != 202 {
			t.Fatalf("event %d: %d", i, rec.Code)
		}
	}
	var sum struct {
		Total    int
		ByAction map[string]int
	}
	if err := json.Unmarshal(call(app, "GET", "/summary", "").Body.Bytes(), &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Total != maxEvents || sum.ByAction["read"] != maxEvents {
		t.Fatalf("summary %+v, want %d events", sum, maxEvents)
	}
	var evs []map[string]any
	_ = json.Unmarshal(call(app, "GET", "/audit", "").Body.Bytes(), &evs)
	if len(evs) != maxEvents || evs[len(evs)-1]["resource"] != fmt.Sprintf("/patients/p-%04d", maxEvents+99) {
		t.Fatalf("audit should keep the newest %d events in order", maxEvents)
	}
}

func TestAuditRejectsEventWithoutAction(t *testing.T) {
	app := appkit.New("privacy-audit", Version)
	Mount(app)
	if rec := call(app, "POST", "/events", `{"actor":"a"}`); rec.Code != 400 {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

func TestAuditSabotageFailsReadiness(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("privacy-audit", Version)
	Mount(app)
	if rec := call(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d, want 503", rec.Code)
	}
}
