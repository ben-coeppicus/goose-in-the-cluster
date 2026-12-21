package appkit

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLoggerShipsLinesToTheConfiguredShipper(t *testing.T) {
	var mu sync.Mutex
	var got, appName string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got += string(b)
		appName = r.URL.Query().Get("app")
		mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	var out bytes.Buffer
	log := newLogger("retail-core", &out, srv.URL, "")
	log.Error("order failed", "dep", "logistics-api")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		ok := strings.Contains(got, "order failed")
		mu.Unlock()
		if ok {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(got, `"dep":"logistics-api"`) || appName != "retail-core" {
		t.Fatalf("shipper saw app=%q body=%q", appName, got)
	}
	if !strings.Contains(out.String(), "order failed") {
		t.Fatal("stdout must still get every line")
	}
}

// A dead or slow shipper never slows or grows the app: lines are dropped.
func TestLoggerNeverBlocksOnADeadShipper(t *testing.T) {
	var out bytes.Buffer
	log := newLogger("x", &out, "http://127.0.0.1:1", "")
	start := time.Now()
	for i := 0; i < 20000; i++ {
		log.Info("line")
	}
	if el := time.Since(start); el > 3*time.Second {
		t.Fatalf("20000 log lines took %s with a dead shipper", el)
	}
	if strings.Count(out.String(), "\n") != 20000 {
		t.Fatal("stdout lost lines")
	}
}

func TestLoggerRefusesAShipperOutsideTheCluster(t *testing.T) {
	var out bytes.Buffer
	log := newLogger("x", &out, "http://example.com", "")
	log.Info("hello")
	if !strings.Contains(out.String(), "hello") {
		t.Fatal("logging must still work")
	}
	if !strings.Contains(out.String(), "GOOSE_LOG_SHIPPER") {
		t.Fatalf("the refusal must be logged: %s", out.String())
	}
}
