package logshipper

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func do(app *appkit.App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestShipsAndReadsBackPerApp(t *testing.T) {
	app := appkit.New("log-shipper", Version)
	Mount(app, "")
	if rec := do(app, "POST", "/logs?app=retail-core", "first\nsecond\n"); rec.Code != http.StatusAccepted {
		t.Fatalf("post: %d %s", rec.Code, rec.Body)
	}
	do(app, "POST", "/logs?app=media-stream", "other")
	var lines []string
	rec := do(app, "GET", "/logs?app=retail-core", "")
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &lines) != nil || len(lines) != 2 || lines[1] != "second" {
		t.Fatalf("read back: %d %s", rec.Code, rec.Body)
	}
}

func TestRingBufferIsBounded(t *testing.T) {
	app := appkit.New("log-shipper", Version)
	s := Mount(app, "")
	for i := 0; i < ringSize+500; i++ {
		s.add("a", "line "+strconv.Itoa(i))
	}
	if n := s.len(); n != ringSize {
		t.Fatalf("holds %d lines, want %d", n, ringSize)
	}
	var lines []string
	_ = json.Unmarshal(do(app, "GET", "/logs?app=a&n=1", "").Body.Bytes(), &lines)
	if len(lines) != 1 || lines[0] != "line "+strconv.Itoa(ringSize+499) {
		t.Fatalf("newest line missing: %v", lines)
	}
}

func TestOversizedBodyIs413AndMissingAppIs400(t *testing.T) {
	app := appkit.New("log-shipper", Version)
	Mount(app, "")
	if rec := do(app, "POST", "/logs?app=a", strings.Repeat("x", maxBody+1)); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized: %d", rec.Code)
	}
	if rec := do(app, "POST", "/logs", "x"); rec.Code != http.StatusBadRequest {
		t.Fatalf("no app: %d", rec.Code)
	}
}

func TestSinkFailureNeverBlocksAndIsCounted(t *testing.T) {
	app := appkit.New("log-shipper", Version)
	Mount(app, "http://127.0.0.1:1")
	start := time.Now()
	if rec := do(app, "POST", "/logs?app=a", "x"); rec.Code != http.StatusAccepted {
		t.Fatalf("post: %d", rec.Code)
	}
	if time.Since(start) > time.Second {
		t.Fatal("the request waited for the sink")
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var st struct{ Failed int }
		_ = json.Unmarshal(do(app, "GET", "/sink/status", "").Body.Bytes(), &st)
		if st.Failed > 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("sink failure was never counted")
}

func TestForwardsToTheSink(t *testing.T) {
	var got atomic.Int32
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.Add(1)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer sink.Close()
	app := appkit.New("log-shipper", Version)
	Mount(app, sink.URL)
	do(app, "POST", "/logs?app=a", "x")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && got.Load() == 0 {
		time.Sleep(50 * time.Millisecond)
	}
	if got.Load() == 0 {
		t.Fatal("nothing reached the sink")
	}
}

func TestShipperSabotageRefusesTraffic(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("log-shipper", Version)
	Mount(app, "")
	if rec := do(app, "GET", "/healthz", ""); rec.Code != 503 {
		t.Fatalf("healthz %d", rec.Code)
	}
	if rec := do(app, "POST", "/logs?app=a", "x"); rec.Code != 503 {
		t.Fatalf("post %d", rec.Code)
	}
}

// One 64 KiB body with no newline is one "line": without a per-line cap the
// 10000-line ring could hold hundreds of MiB.
func TestLongLinesAreTruncatedSoTheRingHasAByteBudget(t *testing.T) {
	app := appkit.New("log-shipper", Version)
	Mount(app, "")
	if rec := do(app, "POST", "/logs?app=a", strings.Repeat("x", maxBody)); rec.Code != http.StatusAccepted {
		t.Fatalf("post: %d", rec.Code)
	}
	var lines []string
	_ = json.Unmarshal(do(app, "GET", "/logs?app=a", "").Body.Bytes(), &lines)
	if len(lines) != 1 || len(lines[0]) > maxLine+len(truncatedMark) {
		t.Fatalf("stored a %d byte line, cap is %d", len(lines[0]), maxLine)
	}
	if !strings.HasSuffix(lines[0], truncatedMark) {
		t.Fatal("a truncated line must say so")
	}
}
