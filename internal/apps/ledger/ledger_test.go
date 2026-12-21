package ledger

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestEntriesAccumulateIntoABalance(t *testing.T) {
	app := appkit.New("finance-ledger", Version)
	Mount(app, t.TempDir())
	for _, b := range []string{`{"account":"retail","amount":500}`, `{"account":"retail","amount":-200}`} {
		if rec := do(app, "POST", "/entries", b); rec.Code != http.StatusCreated {
			t.Fatalf("post %s: %d %s", b, rec.Code, rec.Body)
		}
	}
	rec := do(app, "GET", "/balance/retail", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"balance":300`) {
		t.Fatalf("balance: %d %s", rec.Code, rec.Body)
	}
	if rec := do(app, "GET", "/balance/nobody", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"balance":0`) {
		t.Fatalf("unknown account is an empty balance: %d %s", rec.Code, rec.Body)
	}
}

func TestEntriesSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	first := appkit.New("finance-ledger", Version)
	Mount(first, dir)
	do(first, "POST", "/entries", `{"account":"media","amount":42}`)
	second := appkit.New("finance-ledger", Version)
	Mount(second, dir)
	if rec := do(second, "GET", "/balance/media", ""); !strings.Contains(rec.Body.String(), `"balance":42`) {
		t.Fatalf("balance lost across restart: %s", rec.Body)
	}
}

func TestLedgerRefusesWritesPastItsCap(t *testing.T) {
	app := appkit.New("finance-ledger", Version)
	s := Mount(app, t.TempDir())
	s.maxBytes = 200
	var last int
	for i := 0; i < 50; i++ {
		last = do(app, "POST", "/entries", `{"account":"retail","amount":1}`).Code
	}
	if last != http.StatusInsufficientStorage {
		t.Fatalf("last write %d, want 507", last)
	}
	if rec := do(app, "GET", "/balance/retail", ""); rec.Code != 200 {
		t.Fatalf("reads must keep working at the cap: %d", rec.Code)
	}
}

func TestUnwritableDirFallsBackToMemoryAndSaysSo(t *testing.T) {
	file := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	app := appkit.New("finance-ledger", Version)
	var buf bytes.Buffer
	app.Log = slog.New(slog.NewTextHandler(&buf, nil))
	Mount(app, file) // a file, not a directory: cannot be written under
	if !strings.Contains(buf.String(), "in memory") {
		t.Fatalf("fallback must be logged: %s", buf.String())
	}
	if rec := do(app, "POST", "/entries", `{"account":"a","amount":1}`); rec.Code != http.StatusCreated {
		t.Fatalf("memory fallback must still serve: %d", rec.Code)
	}
}

func TestLedgerRejectsBadEntriesAndSabotage(t *testing.T) {
	app := appkit.New("finance-ledger", Version)
	Mount(app, t.TempDir())
	for _, b := range []string{`{"account":"","amount":1}`, `{"account":"a","amount":0}`, `x`} {
		if rec := do(app, "POST", "/entries", b); rec.Code != 400 {
			t.Errorf("%q: %d", b, rec.Code)
		}
	}
	t.Setenv("GOOSE_SABOTAGE", "true")
	bad := appkit.New("finance-ledger", Version)
	Mount(bad, t.TempDir())
	if rec := do(bad, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(bad, "POST", "/entries", `{"account":"a","amount":1}`); rec.Code != 503 {
		t.Fatalf("entries %d", rec.Code)
	}
}
