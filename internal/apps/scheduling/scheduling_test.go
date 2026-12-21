package scheduling

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func fakeRecords(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/patients/p-0001" {
			_, _ = w.Write([]byte(`{"id":"p-0001","name":"Patient 01"}`))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func mount(t *testing.T, recordsURL string) (*appkit.App, *bytes.Buffer) {
	t.Helper()
	app := appkit.New("scheduling", Version)
	var buf bytes.Buffer
	app.Log = slog.New(slog.NewTextHandler(&buf, nil))
	deps, err := app.Deps("records-service=" + recordsURL)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	return app, &buf
}

func TestBooksAndFetchesAnAppointment(t *testing.T) {
	app, _ := mount(t, fakeRecords(t).URL)
	rec := do(app, "POST", "/appointments", `{"patient":"p-0001","slot":"2026-01-05T09:00"}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"id":"a-1"`) {
		t.Fatalf("book: %d %s", rec.Code, rec.Body)
	}
	if got := do(app, "GET", "/appointments/a-1", ""); got.Code != 200 {
		t.Fatalf("get: %d", got.Code)
	}
	if got := do(app, "GET", "/appointments/nope", ""); got.Code != 404 {
		t.Fatalf("unknown: %d", got.Code)
	}
}

func TestDoubleBookedSlotIsAConflict(t *testing.T) {
	app, _ := mount(t, fakeRecords(t).URL)
	body := `{"patient":"p-0001","slot":"s1"}`
	if rec := do(app, "POST", "/appointments", body); rec.Code != 201 {
		t.Fatalf("first: %d", rec.Code)
	}
	if rec := do(app, "POST", "/appointments", body); rec.Code != http.StatusConflict {
		t.Fatalf("second: %d, want 409", rec.Code)
	}
}

func TestUnknownPatientIs404AndBadInputIs400(t *testing.T) {
	app, _ := mount(t, fakeRecords(t).URL)
	if rec := do(app, "POST", "/appointments", `{"patient":"p-9999","slot":"s"}`); rec.Code != 404 {
		t.Fatalf("unknown patient: %d", rec.Code)
	}
	for _, b := range []string{`{"patient":"","slot":"s"}`, `{"patient":"p-0001","slot":""}`, `x`} {
		if rec := do(app, "POST", "/appointments", b); rec.Code != 400 {
			t.Errorf("%q: %d", b, rec.Code)
		}
	}
}

func TestRecordsDownIs502AndNamesTheDep(t *testing.T) {
	app, logs := mount(t, "http://127.0.0.1:1")
	if rec := do(app, "POST", "/appointments", `{"patient":"p-0001","slot":"s"}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
	if !strings.Contains(logs.String(), "dep=records-service") {
		t.Fatalf("log must name the dep: %s", logs)
	}
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatalf("readiness must not depend on records: %d", rec.Code)
	}
}

func TestStoreIsBoundedAndFreesEvictedSlots(t *testing.T) {
	s := newStore()
	for i := 0; i < maxAppointments+10; i++ {
		if _, ok := s.book("p", "slot-"+strconv.Itoa(i)); !ok {
			t.Fatalf("slot %d refused", i)
		}
	}
	if n := s.len(); n != maxAppointments {
		t.Fatalf("holds %d, want %d", n, maxAppointments)
	}
	if _, ok := s.book("p", "slot-0"); !ok {
		t.Fatal("the evicted appointment's slot should be bookable again")
	}
}

func TestSchedulingSabotageRefusesTraffic(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app, _ := mount(t, fakeRecords(t).URL)
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "POST", "/appointments", `{"patient":"p-0001","slot":"s"}`); rec.Code != 503 {
		t.Fatalf("book %d", rec.Code)
	}
}
