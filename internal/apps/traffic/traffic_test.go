package traffic

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPlanIsBoundedAndOrdered(t *testing.T) {
	low, _ := Plan("low")
	normal, _ := Plan("normal")
	flood, err := Plan("flood")
	if err != nil {
		t.Fatal(err)
	}
	if low >= normal || normal >= flood || flood > 500 {
		t.Fatalf("rates must increase and stay bounded: %d %d %d", low, normal, flood)
	}
	if _, err := Plan("tsunami"); err == nil {
		t.Fatal("unknown rate must be an error")
	}
}

func TestHonkartProfileWalksTheShopInOrder(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	var out bytes.Buffer
	code := Run(context.Background(), []string{"--profile=honkart-flash", "--rate=low", "--url=" + srv.URL, "--duration=300ms"}, &out)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) < 3 || seen[0] != "GET /api/search" || !strings.HasPrefix(seen[1], "POST /api/cart/") || !strings.HasSuffix(seen[1], "/items") || seen[2] != "POST /api/checkout" {
		t.Fatalf("wrong call sequence: %v", seen)
	}
}

func TestRunStopsAtDuration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	start := time.Now()
	if code := Run(context.Background(), []string{"--profile=honkart-flash", "--rate=low", "--url=" + srv.URL, "--duration=300ms"}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("did not stop at its duration")
	}
}

func TestRunSurvivesATargetThatIsDown(t *testing.T) {
	if code := Run(context.Background(), []string{"--profile=honkart-flash", "--rate=low", "--url=http://127.0.0.1:1", "--duration=300ms"}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("a dead target must not fail the job, exit %d", code)
	}
}

func TestRunRejectsBadArguments(t *testing.T) {
	for _, args := range [][]string{
		{"--profile=honkart-flash", "--rate=low", "--url=http://x", "--duration=10m"},
		{"--profile=nope", "--rate=low", "--url=http://x"},
		{"--profile=honkart-flash", "--rate=tsunami", "--url=http://x"},
		{"--profile=honkart-flash", "--rate=low"},
		{"--rate=low", "--url=http://x"},
	} {
		if code := Run(context.Background(), args, &bytes.Buffer{}); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

func TestFeatherworksProfileReadsTheFloor(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
	}))
	defer srv.Close()
	if code := Run(context.Background(), []string{"--profile=featherworks", "--rate=low", "--url=" + srv.URL, "--duration=300ms"}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("exit %d", code)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) == 0 || seen[0] != "GET /api/floor" {
		t.Fatalf("seen %v", seen)
	}
}

func TestStGandersProfileBooksAndReads(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	if code := Run(context.Background(), []string{"--profile=st-ganders", "--rate=low", "--url=" + srv.URL, "--duration=300ms"}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("exit %d", code)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) < 2 || !strings.HasPrefix(seen[0], "GET /api/record/p-") || seen[1] != "POST /api/book" {
		t.Fatalf("seen %v", seen)
	}
}

func TestGagglecorpProfilePlacesRetailOrders(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	if code := Run(context.Background(), []string{"--profile=gagglecorp", "--rate=low", "--url=" + srv.URL, "--duration=300ms"}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("exit %d", code)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) == 0 || seen[0] != "POST /orders" {
		t.Fatalf("seen %v", seen)
	}
}

// A learner-editable CronJob must not be able to aim a flood outside the cluster.
func TestRunRefusesTargetsOutsideTheCluster(t *testing.T) {
	for _, args := range [][]string{
		{"--profile=honkart-flash", "--url=http://example.com"},
		{"--profile=honkart-flash", "--url=http://10.0.0.5:8080"},
		{"--profile=honkart-flash", "--target=evil.example.com"},
		{"--profile=honkart-flash", "--url=http://storefront.svc.cluster.local.evil.com"},
	} {
		if code := Run(context.Background(), args, io.Discard); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

func TestRunAcceptsClusterTargets(t *testing.T) {
	for _, args := range [][]string{
		{"--profile=honkart-flash", "--duration=1s", "--target=storefront"},
		{"--profile=honkart-flash", "--duration=1s", "--url=http://storefront.honkart.svc.cluster.local"},
		{"--profile=honkart-flash", "--duration=1s", "--url=http://127.0.0.1:1"},
	} {
		if code := Run(context.Background(), args, io.Discard); code != 0 {
			t.Errorf("%v: exit %d, want 0", args, code)
		}
	}
}
