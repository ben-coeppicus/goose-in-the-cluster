package ingest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/generator"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

const mib = 1 << 20

func TestIngestAcceptsBatch(t *testing.T) {
	app := appkit.New("telemetry-ingest", Version)
	s := Mount(app)
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/ingest", strings.NewReader(generator.Batch(3))))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if s.BufferedBytes() == 0 {
		t.Fatal("batch not buffered")
	}
	bad := httptest.NewRecorder()
	app.Mux().ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/ingest", strings.NewReader("nope")))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("bad body: %d", bad.Code)
	}
}

// The module's 64Mi limit must be breached by the generator's flood and not by
// normal traffic, within the flush window — the OOM is the clue players read.
func TestIngestMemoryGrowsWithFloodNotNormal(t *testing.T) {
	fill := func(rate string, until int64) (seconds int) {
		s := NewStore()
		bps, size, err := generator.Plan(rate)
		if err != nil {
			t.Fatal(err)
		}
		payload := []byte(generator.Batch(size))
		for sec := 1; sec <= int(flushEvery/time.Second); sec++ {
			for i := 0; i < bps; i++ {
				s.Append(payload)
			}
			if s.BufferedBytes() > until {
				return sec
			}
		}
		return -1
	}
	if sec := fill("normal", 20*mib); sec != -1 {
		t.Fatalf("normal traffic exceeded 20Mi after %ds", sec)
	}
	sec := fill("flood", 64*mib)
	if sec == -1 {
		t.Fatal("flood never exceeded 64Mi inside one flush window")
	}
	if sec > 45 {
		t.Fatalf("flood took %ds to exceed 64Mi; players would wait too long", sec)
	}
}

func TestIngestFlushesAfterInterval(t *testing.T) {
	s := NewStore()
	now := time.Now()
	s.last = now
	s.Append([]byte(generator.Batch(5)))
	s.Tick(now.Add(flushEvery - time.Second))
	if s.BufferedBytes() == 0 {
		t.Fatal("flushed too early")
	}
	s.Tick(now.Add(flushEvery + time.Second))
	if s.BufferedBytes() != 0 {
		t.Fatal("did not flush after the interval")
	}
}

func TestIngestSabotageFailsReadiness(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	app := appkit.New("telemetry-ingest", Version)
	Mount(app)
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("healthz %d, want 503", rec.Code)
	}
}
