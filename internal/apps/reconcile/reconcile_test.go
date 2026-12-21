package reconcile

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeLedger records posted accounts and answers 507 once full entries pass `capacity`.
func fakeLedger(t *testing.T, capacity int) (*httptest.Server, func() []string) {
	var mu sync.Mutex
	var accounts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(r.Body)
		mu.Lock()
		defer mu.Unlock()
		if capacity > 0 && len(accounts) >= capacity {
			http.Error(w, "full", http.StatusInsufficientStorage)
			return
		}
		accounts = append(accounts, buf.String())
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), accounts...) }
}

func TestLegitPostsOneBalancingEntryPerDivision(t *testing.T) {
	srv, posted := fakeLedger(t, 0)
	var out bytes.Buffer
	if code := Run(context.Background(), []string{"--target=" + srv.URL, "--divisions=all"}, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	got := strings.Join(posted(), " ")
	for _, d := range []string{"retail", "logistics", "media", "finance"} {
		if !strings.Contains(got, d) {
			t.Errorf("no entry for %s: %s", d, got)
		}
	}
	if len(posted()) != 4 {
		t.Fatalf("%d entries, want 4", len(posted()))
	}
}

func TestLegitFailureExitsOneAndNamesTheDivision(t *testing.T) {
	srv, _ := fakeLedger(t, 1)
	var out bytes.Buffer
	if code := Run(context.Background(), []string{"--target=" + srv.URL}, &out); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, "division") {
		t.Fatalf("last line must name the division: %s", last)
	}
}

func TestTamperedFillsTheLedgerUntilItRefusesAndIsBounded(t *testing.T) {
	srv, posted := fakeLedger(t, 50)
	var out bytes.Buffer
	code := Run(context.Background(), []string{"--target=" + srv.URL, "--mode=tampered"}, &out)
	if code != 1 {
		t.Fatalf("exit %d, want 1 (the ledger refused)", code)
	}
	if n := len(posted()); n != 50 {
		t.Fatalf("posted %d, want 50 until the 507", n)
	}
	// An endless ledger must still stop.
	endless, again := fakeLedger(t, 0)
	Run(context.Background(), []string{"--target=" + endless.URL, "--mode=tampered"}, &bytes.Buffer{})
	if n := len(again()); n > maxTamperPosts {
		t.Fatalf("posted %d, cap is %d", n, maxTamperPosts)
	}
}

func TestTamperedViaEnv(t *testing.T) {
	t.Setenv("GOOSE_TAMPERED", "true")
	srv, posted := fakeLedger(t, 3)
	Run(context.Background(), []string{"--target=" + srv.URL}, &bytes.Buffer{})
	if len(posted()) != 3 {
		t.Fatalf("env must select the tampered form: %d posts", len(posted()))
	}
}

func TestRefusesUnknownTargets(t *testing.T) {
	var out bytes.Buffer
	for _, target := range []string{"http://evil.example.com", "http://10.0.0.5", "ftp://x"} {
		if code := Run(context.Background(), []string{"--target=" + target, "--mode=tampered"}, &out); code != 2 {
			t.Errorf("%s: exit %d, want 2", target, code)
		}
	}
}

func TestBadArgumentsExitTwo(t *testing.T) {
	for _, args := range [][]string{{"--mode=sideways"}, {"--divisions=moon"}, {"--nope"}} {
		if code := Run(context.Background(), args, &bytes.Buffer{}); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}
