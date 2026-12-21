package payments

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, method, path, body string, hdr ...string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	app.Mux().ServeHTTP(rec, req)
	return rec
}

func TestPaymentsCapturesAndFetches(t *testing.T) {
	app := appkit.New("payments", Version)
	Mount(app)
	rec := do(app, "POST", "/charges", `{"order":"o-1","amount":4200}`)
	var c charge
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &c) != nil || c.ID == "" || c.Status != "captured" {
		t.Fatalf("charge: %d %s", rec.Code, rec.Body)
	}
	if got := do(app, "GET", "/charges/"+c.ID, ""); got.Code != 200 {
		t.Fatalf("get: %d", got.Code)
	}
	if got := do(app, "GET", "/charges/nope", ""); got.Code != 404 {
		t.Fatalf("unknown: %d", got.Code)
	}
}

func TestPaymentsRejectsBadAmount(t *testing.T) {
	app := appkit.New("payments", Version)
	Mount(app)
	for _, b := range []string{`{"order":"o","amount":0}`, `{"order":"o","amount":-5}`, `{"order":"","amount":5}`, `junk`} {
		if rec := do(app, "POST", "/charges", b); rec.Code != 400 {
			t.Errorf("%q: %d", b, rec.Code)
		}
	}
}

func TestPaymentsIdempotencyKeyReplays(t *testing.T) {
	app := appkit.New("payments", Version)
	Mount(app)
	a := do(app, "POST", "/charges", `{"order":"o-1","amount":100}`, "Idempotency-Key", "k1")
	b := do(app, "POST", "/charges", `{"order":"o-1","amount":100}`, "Idempotency-Key", "k1")
	if a.Code != 201 || b.Code != 201 || a.Body.String() != b.Body.String() {
		t.Fatalf("replay differs: %s vs %s", a.Body, b.Body)
	}
	if m := do(app, "GET", "/metrics", "").Body.String(); !strings.Contains(m, "payments_charges_total 1") {
		t.Fatalf("want one charge counted:\n%s", m)
	}
}

func TestPaymentsSabotageRefusesCharges(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("payments", Version)
	Mount(app)
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "POST", "/charges", `{"order":"o","amount":1}`); rec.Code != 503 {
		t.Fatalf("charge %d", rec.Code)
	}
}

func TestPaymentsLedgerIsBounded(t *testing.T) {
	app := appkit.New("payments", Version)
	s := Mount(app)
	for i := 0; i < maxCharges+25; i++ {
		s.capture("o", 1, "")
	}
	if n := s.len(); n != maxCharges {
		t.Fatalf("ledger holds %d, want cap %d", n, maxCharges)
	}
}

func TestPaymentsKeyIndexIsBoundedWithTheLedger(t *testing.T) {
	app := appkit.New("payments", Version)
	s := Mount(app)
	for i := 0; i < maxCharges+50; i++ {
		s.capture("o", 100, "key-"+strconv.Itoa(i))
	}
	s.mu.Lock()
	n := len(s.byKey)
	s.mu.Unlock()
	if n > maxCharges {
		t.Fatalf("%d idempotency keys retained for a ledger of %d", n, maxCharges)
	}
}
