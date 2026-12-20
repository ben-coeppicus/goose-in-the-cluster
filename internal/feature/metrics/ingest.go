package metrics

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgmetrics "github.com/ben-coeppicus/goose-in-the-cluster/pkg/metrics"
)

// Ingest is the reference collector endpoint: it accepts an anonymous batch and
// dedups retries by batchId (24h retention). The provided key is checked against
// the configured collector key; an empty configured key accepts any caller.
func (s *Service) Ingest(ctx context.Context, key string, batch api.MetricsBatch) (api.MetricsIngestResult, error) {
	if s.collectorKey != "" && key != s.collectorKey {
		return api.MetricsIngestResult{}, apperr.Unauthorized("invalid collector key")
	}
	if batch.BatchId == "" {
		return api.MetricsIngestResult{}, apperr.BadRequest(apperr.CodeValidation, "batchId is required")
	}
	if len(batch.Events) == 0 {
		return api.MetricsIngestResult{}, apperr.BadRequest(apperr.CodeValidation, "batch must carry at least one event")
	}
	if prev, err := s.st.Q.GetMetricsBatch(ctx, batch.BatchId); err == nil {
		dup := true
		return api.MetricsIngestResult{Accepted: int(prev.Accepted), Duplicate: &dup}, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return api.MetricsIngestResult{}, apperr.Wrap(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.st.Q.SaveMetricsBatch(ctx, storegen.SaveMetricsBatchParams{
		BatchID: batch.BatchId, Accepted: int64(len(batch.Events)), ReceivedAt: now,
	}); err != nil {
		return api.MetricsIngestResult{}, apperr.Wrap(err)
	}
	dup := false
	return api.MetricsIngestResult{Accepted: len(batch.Events), Duplicate: &dup}, nil
}

// EnqueuePoint queues one anonymous point when consent is yes. It uses the
// rotating per-session sessionRef (never a player identifier) and is a no-op
// otherwise. Fields must carry only slugs, enums, durations and counts.
func (s *Service) EnqueuePoint(ctx context.Context, name string, fields map[string]any) error {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return apperr.Wrap(err)
	}
	if api.MetricsChoice(sess.MetricsConsent) != api.MetricsChoiceYes {
		return nil
	}
	state, err := s.st.Q.GetMetricsState(ctx)
	if err != nil {
		return apperr.Wrap(err)
	}
	ref := state.SessionRef
	if ref == "" {
		ref = ids.New()
		if err := s.st.Q.SetMetricsSessionRef(ctx, ref); err != nil {
			return apperr.Wrap(err)
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.st.Q.EnqueueMetric(ctx, storegen.EnqueueMetricParams{
		ID: ids.New(), Name: name, At: now, SessionRef: ref,
		Point: jsonx.ToString(fields), CreatedAt: now,
	}); err != nil {
		return apperr.Wrap(err)
	}
	return apperr.Wrap(s.st.Q.AddMetricsCounters(ctx, storegen.AddMetricsCountersParams{
		Queued: 1, Sent: 0, LastSendAt: state.LastSendAt, LastError: state.LastError,
	}))
}

// Drain sends queued points through the configured collector, marks them sent
// and updates the counters. It is gated on consent and records any send failure
// as lastError without losing the queue.
func (s *Service) Drain(ctx context.Context) error {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return apperr.Wrap(err)
	}
	if api.MetricsChoice(sess.MetricsConsent) != api.MetricsChoiceYes {
		return nil
	}
	state, err := s.st.Q.GetMetricsState(ctx)
	if err != nil {
		return apperr.Wrap(err)
	}
	rows, err := s.st.Q.ListPendingMetrics(ctx, drainBatch)
	if err != nil {
		return apperr.Wrap(err)
	}
	if len(rows) == 0 {
		return nil
	}
	points := make([]pkgmetrics.Point, 0, len(rows))
	for _, r := range rows {
		fields := map[string]any{}
		_ = jsonx.Unmarshal(r.Point, &fields)
		points = append(points, pkgmetrics.Point{
			Name: r.Name, At: timex.Parse(r.At), SessionRef: r.SessionRef, Fields: fields,
		})
	}
	if err := s.collector.Send(ctx, points); err != nil {
		msg := err.Error()
		_ = s.st.Q.AddMetricsCounters(ctx, storegen.AddMetricsCountersParams{
			Queued: 0, Sent: 0, LastSendAt: state.LastSendAt, LastError: &msg,
		})
		return apperr.Wrap(err)
	}
	for _, r := range rows {
		if err := s.st.Q.MarkMetricsSent(ctx, r.ID); err != nil {
			return apperr.Wrap(err)
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return apperr.Wrap(s.st.Q.AddMetricsCounters(ctx, storegen.AddMetricsCountersParams{
		Queued: 0, Sent: int64(len(points)), LastSendAt: &now, LastError: nil,
	}))
}
