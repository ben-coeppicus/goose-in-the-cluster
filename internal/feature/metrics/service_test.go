package metrics

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgmetrics "github.com/ben-coeppicus/goose-in-the-cluster/pkg/metrics"
)

// recordingCollector captures drained points so tests can assert the pipeline.
type recordingCollector struct{ points []pkgmetrics.Point }

func (c *recordingCollector) Name() string { return "recording" }
func (c *recordingCollector) Send(_ context.Context, points []pkgmetrics.Point) error {
	c.points = append(c.points, points...)
	return nil
}

func newService(t *testing.T) (*Service, *store.Store, *recordingCollector, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	col := &recordingCollector{}
	return New(st, testutil.NewBus(st), col, ""), st, col, context.Background()
}

func enableConsent(t *testing.T, s *Service, ctx context.Context) {
	t.Helper()
	if _, err := s.SetConsent(ctx, api.MetricsConsentRequest{Choice: api.MetricsConsentRequestChoiceYes}); err != nil {
		t.Fatalf("enable consent: %v", err)
	}
}

func TestConsentSetGet(t *testing.T) {
	s, _, _, ctx := newService(t)

	// Unset by default.
	got, err := s.Consent(ctx)
	if err != nil {
		t.Fatalf("consent: %v", err)
	}
	if got.Choice != api.MetricsChoiceUnset {
		t.Fatalf("expected unset, got %s", got.Choice)
	}

	// unset is not an acceptable answer.
	if _, err := s.SetConsent(ctx, api.MetricsConsentRequest{Choice: api.MetricsConsentRequestChoice("unset")}); err == nil {
		t.Fatal("expected rejection of unset")
	}

	// yes is recorded with a timestamp.
	got, err = s.SetConsent(ctx, api.MetricsConsentRequest{Choice: api.MetricsConsentRequestChoiceYes})
	if err != nil {
		t.Fatalf("set yes: %v", err)
	}
	if got.Choice != api.MetricsChoiceYes || got.ChosenAt == nil {
		t.Fatalf("bad consent: %+v", got)
	}
	got, err = s.Consent(ctx)
	if err != nil || got.Choice != api.MetricsChoiceYes {
		t.Fatalf("get consent: %v %+v", err, got)
	}

	// Revisiting to no is allowed.
	got, err = s.SetConsent(ctx, api.MetricsConsentRequest{Choice: api.MetricsConsentRequestChoiceNo})
	if err != nil || got.Choice != api.MetricsChoiceNo {
		t.Fatalf("set no: %v %+v", err, got)
	}
}

func TestStatus(t *testing.T) {
	s, _, _, ctx := newService(t)

	// Disabled while unset.
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if st.Enabled || st.Consent != api.MetricsChoiceUnset {
		t.Fatalf("expected disabled/unset, got %+v", st)
	}

	enableConsent(t, s, ctx)
	if err := s.EnqueuePoint(ctx, "run.started", map[string]any{"moduleSlug": "the-night-outage"}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	st, err = s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if !st.Enabled || st.Consent != api.MetricsChoiceYes {
		t.Fatalf("expected enabled/yes, got %+v", st)
	}
	if st.Queued != 1 || st.Sent != 0 {
		t.Fatalf("expected queued=1 sent=0, got %+v", st)
	}
	if st.Categories == nil || len(*st.Categories) != 3 {
		t.Fatalf("expected three categories, got %+v", st.Categories)
	}
}

func TestDestinationSetGet(t *testing.T) {
	s, _, _, ctx := newService(t)

	def, err := s.Destination(ctx)
	if err != nil {
		t.Fatalf("destination: %v", err)
	}
	if def.Collector != "noop" {
		t.Fatalf("expected default noop, got %s", def.Collector)
	}

	want := api.MetricsDestination{
		Collector: "http",
		Endpoint:  ptr.To("http://localhost:8080/metrics/events"),
		KeyRef:    ptr.To("keychain:goose-collector"),
	}
	got, err := s.SetDestination(ctx, want)
	if err != nil {
		t.Fatalf("set destination: %v", err)
	}
	if got.Collector != want.Collector || got.Endpoint == nil || *got.Endpoint != *want.Endpoint {
		t.Fatalf("bad destination: %+v", got)
	}
	if got.KeyRef == nil || *got.KeyRef != *want.KeyRef {
		t.Fatalf("expected keyRef preserved, got %+v", got)
	}
	got, err = s.Destination(ctx)
	if err != nil || got.Collector != "http" {
		t.Fatalf("get destination: %v %+v", err, got)
	}

	// Empty collector is rejected.
	if _, err := s.SetDestination(ctx, api.MetricsDestination{}); err == nil {
		t.Fatal("expected rejection of empty collector")
	}
}

func TestIngestIdempotency(t *testing.T) {
	s, _, _, ctx := newService(t)
	batch := api.MetricsBatch{
		BatchId: ids.New(),
		Events:  []api.MetricEvent{{Name: "run.started", At: time.Now().UTC()}},
		SentAt:  time.Now().UTC(),
	}

	first, err := s.Ingest(ctx, "", batch)
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if first.Accepted != 1 || first.Duplicate == nil || *first.Duplicate {
		t.Fatalf("expected accepted=1 duplicate=false, got %+v", first)
	}

	// Retry with the same batchId is a duplicate.
	dup, err := s.Ingest(ctx, "", batch)
	if err != nil {
		t.Fatalf("ingest retry: %v", err)
	}
	if dup.Accepted != 1 || dup.Duplicate == nil || !*dup.Duplicate {
		t.Fatalf("expected duplicate=true, got %+v", dup)
	}

	// Empty batches are rejected.
	if _, err := s.Ingest(ctx, "", api.MetricsBatch{BatchId: ids.New()}); err == nil {
		t.Fatal("expected rejection of empty batch")
	}
}

func TestIngestCollectorKey(t *testing.T) {
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	s := New(st, testutil.NewBus(st), nil, "secret")
	ctx := context.Background()
	batch := api.MetricsBatch{
		BatchId: ids.New(),
		Events:  []api.MetricEvent{{Name: "honk.called", At: time.Now().UTC()}},
		SentAt:  time.Now().UTC(),
	}
	if _, err := s.Ingest(ctx, "wrong", batch); err == nil {
		t.Fatal("expected rejection of wrong collector key")
	}
	if _, err := s.Ingest(ctx, "secret", batch); err != nil {
		t.Fatalf("ingest with key: %v", err)
	}
}

func TestEnqueueGatedByConsent(t *testing.T) {
	s, st, _, ctx := newService(t)

	// unset: nothing queued.
	if err := s.EnqueuePoint(ctx, "run.started", map[string]any{"moduleSlug": "m"}); err != nil {
		t.Fatalf("enqueue unset: %v", err)
	}
	if n, _ := st.Q.CountQueuedMetrics(ctx); n != 0 {
		t.Fatalf("expected 0 queued while unset, got %d", n)
	}

	// no: still nothing queued.
	if _, err := s.SetConsent(ctx, api.MetricsConsentRequest{Choice: api.MetricsConsentRequestChoiceNo}); err != nil {
		t.Fatalf("set no: %v", err)
	}
	if err := s.EnqueuePoint(ctx, "run.started", map[string]any{"moduleSlug": "m"}); err != nil {
		t.Fatalf("enqueue no: %v", err)
	}
	if n, _ := st.Q.CountQueuedMetrics(ctx); n != 0 {
		t.Fatalf("expected 0 queued with consent=no, got %d", n)
	}

	// yes: queued with a rotating anonymous sessionRef.
	enableConsent(t, s, ctx)
	if err := s.EnqueuePoint(ctx, "run.started", map[string]any{"moduleSlug": "m"}); err != nil {
		t.Fatalf("enqueue yes: %v", err)
	}
	if n, _ := st.Q.CountQueuedMetrics(ctx); n != 1 {
		t.Fatalf("expected 1 queued with consent=yes, got %d", n)
	}
	state, err := st.Q.GetMetricsState(ctx)
	if err != nil || state.SessionRef == "" {
		t.Fatalf("expected a sessionRef, got %+v (%v)", state, err)
	}
}

func TestDrain(t *testing.T) {
	s, st, col, ctx := newService(t)
	enableConsent(t, s, ctx)
	for _, name := range []string{"run.started", "run.ended"} {
		if err := s.EnqueuePoint(ctx, name, map[string]any{"moduleSlug": "m"}); err != nil {
			t.Fatalf("enqueue %s: %v", name, err)
		}
	}
	if err := s.Drain(ctx); err != nil {
		t.Fatalf("drain: %v", err)
	}
	if len(col.points) != 2 {
		t.Fatalf("expected 2 drained points, got %d", len(col.points))
	}
	if n, _ := st.Q.CountQueuedMetrics(ctx); n != 0 {
		t.Fatalf("expected empty queue after drain, got %d", n)
	}
	status, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Sent != 2 || status.LastSendAt == nil {
		t.Fatalf("expected sent=2 with lastSendAt, got %+v", status)
	}
}

func TestCatalog(t *testing.T) {
	s, _, _, ctx := newService(t)
	cat, err := s.Catalog(ctx)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if len(cat.Points) != 27 {
		t.Fatalf("expected 27 points, got %d", len(cat.Points))
	}
	counts := map[api.MetricCategory]int{}
	for _, p := range cat.Points {
		counts[p.Category]++
		if p.Name == "" || p.Description == "" {
			t.Fatalf("point missing name/description: %+v", p)
		}
	}
	if counts[api.MetricCategoryGameplay] != 16 || counts[api.MetricCategoryLearning] != 7 || counts[api.MetricCategorySetup] != 4 {
		t.Fatalf("unexpected category counts: %+v", counts)
	}
}
