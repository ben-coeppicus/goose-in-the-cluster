package generator

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestPlanIsBoundedAndOrdered(t *testing.T) {
	low, _, err := Plan("low")
	if err != nil {
		t.Fatal(err)
	}
	normal, nSize, _ := Plan("normal")
	flood, fSize, _ := Plan("flood")
	if !(low < normal && normal < flood) {
		t.Fatalf("rates must increase: %d %d %d", low, normal, flood)
	}
	if flood > 500 || fSize > 200 || nSize > 200 {
		t.Fatalf("flood must stay bounded, got %d/s x %d", flood, fSize)
	}
	if _, _, err := Plan("tsunami"); err == nil {
		t.Fatal("unknown rate must be an error")
	}
}

func TestGeneratorStopsAtDurationAndPostsBatches(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ingest" {
			t.Errorf("path %s", r.URL.Path)
		}
		hits.Add(1)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	var out bytes.Buffer
	start := time.Now()
	code := Run(context.Background(), []string{"--rate=low", "--url=" + srv.URL, "--duration=400ms"}, &out)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("did not stop at its duration")
	}
	if hits.Load() == 0 {
		t.Fatal("no batches posted")
	}
}

func TestGeneratorRejectsDurationBeyondCap(t *testing.T) {
	var out bytes.Buffer
	if code := Run(context.Background(), []string{"--rate=low", "--url=http://x", "--duration=10m"}, &out); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
}

func TestGeneratorStopsOnContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(202) }))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() {
		done <- Run(ctx, []string{"--rate=low", "--url=" + srv.URL, "--duration=60s"}, &bytes.Buffer{})
	}()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run ignored cancellation")
	}
}
