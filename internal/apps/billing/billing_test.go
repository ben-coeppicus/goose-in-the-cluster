package billing

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
			_, _ = w.Write([]byte(`{"id":"p-0001"}`))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func mount(t *testing.T, spec string) (*appkit.App, *bytes.Buffer) {
	t.Helper()
	app := appkit.New("billing", Version)
	var buf bytes.Buffer
	app.Log = slog.New(slog.NewTextHandler(&buf, nil))
	deps, err := app.Deps(spec)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	return app, &buf
}

func TestInvoiceCreatedAndFetched(t *testing.T) {
	app, _ := mount(t, "records-service="+fakeRecords(t).URL)
	rec := do(app, "POST", "/invoices", `{"patient":"p-0001","amount":1200}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"id":"inv-1"`) {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	if got := do(app, "GET", "/invoices/inv-1", ""); got.Code != 200 {
		t.Fatalf("get: %d", got.Code)
	}
	if got := do(app, "GET", "/invoices/nope", ""); got.Code != 404 {
		t.Fatalf("unknown: %d", got.Code)
	}
}

func TestInvoiceValidation(t *testing.T) {
	app, _ := mount(t, "records-service="+fakeRecords(t).URL)
	if rec := do(app, "POST", "/invoices", `{"patient":"p-9999","amount":5}`); rec.Code != 404 {
		t.Fatalf("unknown patient: %d", rec.Code)
	}
	for _, b := range []string{`{"patient":"p-0001","amount":0}`, `{"patient":"","amount":5}`, `x`} {
		if rec := do(app, "POST", "/invoices", b); rec.Code != 400 {
			t.Errorf("%q: %d", b, rec.Code)
		}
	}
}

func TestRecordsDownIs502(t *testing.T) {
	app, logs := mount(t, "records-service=http://127.0.0.1:1")
	if rec := do(app, "POST", "/invoices", `{"patient":"p-0001","amount":5}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d", rec.Code)
	}
	if !strings.Contains(logs.String(), "dep=records-service") {
		t.Fatalf("log: %s", logs)
	}
}

func TestInvoiceStoreIsBounded(t *testing.T) {
	s := newStore()
	for i := 0; i < maxInvoices+20; i++ {
		s.create("p", 1)
	}
	if n := s.len(); n != maxInvoices {
		t.Fatalf("holds %d, want %d", n, maxInvoices)
	}
}

func TestBillingReportsAccessToPrivacyAudit(t *testing.T) {
	got := make(chan string, 4)
	audit := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/events" {
			select {
			case got <- r.Method:
			default:
			}
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer audit.Close()
	app, _ := mount(t, "records-service="+fakeRecords(t).URL+",privacy-audit="+audit.URL)
	do(app, "POST", "/invoices", `{"patient":"p-0001","amount":5}`)
	select {
	case <-got:
	case <-time.After(2 * time.Second):
		t.Fatal("no audit event delivered")
	}
}

func TestBillingSurvivesAuditDown(t *testing.T) {
	app, _ := mount(t, "records-service="+fakeRecords(t).URL+",privacy-audit=http://127.0.0.1:1")
	if rec := do(app, "POST", "/invoices", `{"patient":"p-0001","amount":5}`); rec.Code != 201 {
		t.Fatalf("audit down must not fail the request: %d", rec.Code)
	}
}

func TestBillingSabotageRefusesTraffic(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app, _ := mount(t, "records-service="+fakeRecords(t).URL)
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "POST", "/invoices", `{"patient":"p-0001","amount":5}`); rec.Code != 503 {
		t.Fatalf("create %d", rec.Code)
	}
}
