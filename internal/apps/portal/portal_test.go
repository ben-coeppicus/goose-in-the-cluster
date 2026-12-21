package portal

import (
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

func mount(t *testing.T, spec string) *appkit.App {
	t.Helper()
	app := appkit.New("patient-portal", Version)
	deps, err := app.Deps(spec)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	return app
}

func TestPortalBooksThroughScheduling(t *testing.T) {
	sch := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/appointments" {
			t.Errorf("scheduling got %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"a-1"}`))
	}))
	defer sch.Close()
	app := mount(t, "scheduling="+sch.URL)
	if rec := do(app, "POST", "/api/book", `{"patient":"p-0001","slot":"s"}`); rec.Code != 201 || !strings.Contains(rec.Body.String(), "a-1") {
		t.Fatalf("book: %d %s", rec.Code, rec.Body)
	}
}

func TestPortalReadsRecordsThrough(t *testing.T) {
	rs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/patients/p-0003" {
			t.Errorf("records got %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"id":"p-0003"}`))
	}))
	defer rs.Close()
	app := mount(t, "records-service="+rs.URL)
	if rec := do(app, "GET", "/api/record/p-0003", ""); rec.Code != 200 {
		t.Fatalf("record: %d", rec.Code)
	}
}

func TestPortalFailsSoftAndStaysReady(t *testing.T) {
	app := mount(t, "scheduling=http://127.0.0.1:1,records-service=http://127.0.0.1:1")
	if rec := do(app, "POST", "/api/book", `{"patient":"p","slot":"s"}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("book: %d", rec.Code)
	}
	if rec := do(app, "GET", "/api/record/p-1", ""); rec.Code != http.StatusBadGateway {
		t.Fatalf("record: %d", rec.Code)
	}
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatalf("healthz: %d", rec.Code)
	}
	if rec := do(app, "GET", "/", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "St. Gander") {
		t.Fatalf("page: %d", rec.Code)
	}
}

func TestPortalWithoutDepsIs502(t *testing.T) {
	app := mount(t, "")
	if rec := do(app, "POST", "/api/book", `{}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestPortalSabotageFailsReadiness(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := mount(t, "")
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "POST", "/api/book", `{}`); rec.Code != 503 {
		t.Fatalf("book %d", rec.Code)
	}
}

func TestPortalMapsDependency5xxTo502(t *testing.T) {
	rec := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "records down", http.StatusInternalServerError)
	}))
	defer rec.Close()
	app := mount(t, "records-service="+rec.URL)
	if got := do(app, "GET", "/api/record/p-1", ""); got.Code != http.StatusBadGateway {
		t.Fatalf("upstream 500 came back as %d, want 502", got.Code)
	}
}
