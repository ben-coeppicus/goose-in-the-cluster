package records

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

const leaked = "honkart-was-here-2am"

func call(app *appkit.App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestRecordsNeverLogsPasswordButWarnsAboutIt(t *testing.T) {
	t.Setenv("DB_USER", "records")
	t.Setenv("DB_PASSWORD", leaked)
	var buf bytes.Buffer
	app := appkit.New("records-service", Version)
	app.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	Mount(app, nil)
	call(app, "GET", "/patients", "")
	if strings.Contains(buf.String(), leaked) {
		t.Fatalf("password leaked into logs:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), "DB_PASSWORD") {
		t.Fatalf("expected a warning naming DB_PASSWORD, got:\n%s", buf.String())
	}
}

func TestRecordsStaysQuietAboutAStrongPassword(t *testing.T) {
	t.Setenv("DB_PASSWORD", "k7Qz9-vR2m-Xw4Lp-81nB-Ty6D")
	var buf bytes.Buffer
	app := appkit.New("records-service", Version)
	app.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	Mount(app, nil)
	if strings.Contains(buf.String(), "WARN") {
		t.Fatalf("no warning expected:\n%s", buf.String())
	}
}

func TestRecordsServesSeededPatients(t *testing.T) {
	app := appkit.New("records-service", Version)
	Mount(app, nil)
	var list []map[string]any
	if err := json.Unmarshal(call(app, "GET", "/patients", "").Body.Bytes(), &list); err != nil || len(list) != 20 {
		t.Fatalf("want 20 patients, got %d (%v)", len(list), err)
	}
	if rec := call(app, "GET", "/patients/p-0001", ""); rec.Code != 200 {
		t.Fatalf("GET p-0001: %d", rec.Code)
	}
	if rec := call(app, "GET", "/patients/nope", ""); rec.Code != 404 {
		t.Fatalf("GET unknown: %d", rec.Code)
	}
	if rec := call(app, "POST", "/patients", `{"name":""}`); rec.Code != 400 {
		t.Fatalf("empty name: %d", rec.Code)
	}
}

func TestRecordsSurvivesAuditDown(t *testing.T) {
	t.Setenv("PRIVACY_AUDIT_URL", "http://127.0.0.1:1")
	app := appkit.New("records-service", Version)
	Mount(app, nil)
	if rec := call(app, "GET", "/patients", ""); rec.Code != 200 {
		t.Fatalf("request failed because audit is down: %d", rec.Code)
	}
}

func TestRecordsDeliversAuditEvents(t *testing.T) {
	got := make(chan map[string]any, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ev map[string]any
		_ = json.NewDecoder(r.Body).Decode(&ev)
		select {
		case got <- ev:
		default:
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	t.Setenv("PRIVACY_AUDIT_URL", srv.URL)
	app := appkit.New("records-service", Version)
	Mount(app, nil)
	call(app, "GET", "/patients/p-0003", "")
	select {
	case ev := <-got:
		if ev["action"] != "read" || ev["resource"] != "/patients/p-0003" {
			t.Fatalf("unexpected event %v", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no audit event delivered")
	}
}

func TestRecordsSabotageFailsReadiness(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("records-service", Version)
	Mount(app, nil)
	if rec := call(app, "GET", "/healthz", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("healthz %d, want 503", rec.Code)
	}
}

func TestRecordsDeliversAuditEventsToAuditDep(t *testing.T) {
	got := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case got <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	app := appkit.New("records-service", Version)
	deps, err := app.Deps("privacy-audit=" + srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	Mount(app, deps)
	call(app, "GET", "/patients/p-0003", "")
	select {
	case <-got:
	case <-time.After(2 * time.Second):
		t.Fatal("no audit event delivered via the privacy-audit dep")
	}
}
