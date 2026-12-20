// Package metrics implements anonymous usage metrics (FR-52). Consent is a
// forced binary choice (yes/no, no default) that lives on the session row and
// gates all collection. The public catalog is the transparency contract: every
// point that may ever be sent. The destination is runtime-pluggable (pkg/metrics)
// and points are anonymous only — never personal identifiers. The reference
// ingest endpoint dedups batches by batchId.
package metrics

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgmetrics "github.com/ben-coeppicus/goose-in-the-cluster/pkg/metrics"
)

// drainBatch caps how many queued points one Drain sends to the collector.
const drainBatch = 100

// Service owns consent, the transparency catalog, the pluggable destination and
// the anonymous point pipeline (enqueue + drain).
type Service struct {
	st           *store.Store
	bus          *events.Bus
	collector    pkgmetrics.Collector
	collectorKey string
}

// New builds the metrics service. A nil collector falls back to Noop. The
// collectorKey guards the reference ingest endpoint; when empty, ingest accepts
// any caller (deployments should set it).
func New(st *store.Store, bus *events.Bus, collector pkgmetrics.Collector, collectorKey string) *Service {
	if collector == nil {
		collector = pkgmetrics.Noop{}
	}
	return &Service{st: st, bus: bus, collector: collector, collectorKey: collectorKey}
}

// Consent returns the current forced choice (unset/yes/no) from the session.
func (s *Service) Consent(ctx context.Context) (api.MetricsConsent, error) {
	row, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.MetricsConsent{}, apperr.Wrap(err)
	}
	return projectConsent(row), nil
}

// SetConsent answers the forced choice (host, FR-52). Only yes or no is a valid
// answer — unset is rejected. Changing to no stops collection immediately
// (EnqueuePoint and Drain are gated on consent).
func (s *Service) SetConsent(ctx context.Context, req api.MetricsConsentRequest) (api.MetricsConsent, error) {
	if req.Choice != api.MetricsConsentRequestChoiceYes && req.Choice != api.MetricsConsentRequestChoiceNo {
		return api.MetricsConsent{}, apperr.BadRequest(apperr.CodeValidation, "metrics consent must be yes or no")
	}
	row, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.MetricsConsent{}, apperr.Wrap(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.st.Q.SetMetricsConsent(ctx, storegen.SetMetricsConsentParams{
		MetricsConsent:  string(req.Choice),
		MetricsChosenAt: &now,
		MetricsChosenBy: row.HostPlayerID,
		ID:              row.ID,
	}); err != nil {
		return api.MetricsConsent{}, apperr.Wrap(err)
	}
	if s.bus != nil {
		_, _ = s.bus.Publish(ctx, events.Input{
			Type: "metrics.consent", Actor: "system",
			Payload: map[string]any{"choice": string(req.Choice)},
		})
	}
	return s.Consent(ctx)
}

// Status renders collector status (host): consent, the plugged collector, queue
// depth and last-send state.
func (s *Service) Status(ctx context.Context) (api.MetricsStatus, error) {
	state, err := s.st.Q.GetMetricsState(ctx)
	if err != nil {
		return api.MetricsStatus{}, apperr.Wrap(err)
	}
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.MetricsStatus{}, apperr.Wrap(err)
	}
	queued, err := s.st.Q.CountQueuedMetrics(ctx)
	if err != nil {
		return api.MetricsStatus{}, apperr.Wrap(err)
	}
	consent := api.MetricsChoice(sess.MetricsConsent)
	enabled := consent == api.MetricsChoiceYes
	collector := state.Collector
	if collector == "" {
		collector = s.collector.Name()
	}
	status := api.MetricsStatus{
		Enabled:     enabled,
		Consent:     consent,
		Collector:   collector,
		Destination: state.Endpoint,
		Queued:      int(queued),
		Sent:        int(state.Sent),
		LastError:   state.LastError,
	}
	rate := float32(state.SamplingRate)
	status.SamplingRate = &rate
	if enabled {
		cats := []api.MetricCategory{
			api.MetricCategoryGameplay, api.MetricCategoryLearning, api.MetricCategorySetup,
		}
		status.Categories = &cats
	}
	if state.LastSendAt != nil {
		t := parseTime(*state.LastSendAt)
		status.LastSendAt = &t
	}
	return status, nil
}

// Catalog returns the public transparency catalog of every typed point that may
// be sent (FR-52). Consent stays binary; the catalog is what makes it informed.
func (s *Service) Catalog(ctx context.Context) (api.MetricsCatalog, error) {
	return api.MetricsCatalog{Points: catalogPoints}, nil
}

// Destination returns the current collector destination (host). Only the key
// reference is exposed — never the key itself.
func (s *Service) Destination(ctx context.Context) (api.MetricsDestination, error) {
	state, err := s.st.Q.GetMetricsState(ctx)
	if err != nil {
		return api.MetricsDestination{}, apperr.Wrap(err)
	}
	return projectDestination(state), nil
}

// SetDestination re-plugs the destination (host/owner, FR-52). Consent still
// gates sending. The key is stored by reference only.
func (s *Service) SetDestination(ctx context.Context, req api.MetricsDestination) (api.MetricsDestination, error) {
	if req.Collector == "" {
		return api.MetricsDestination{}, apperr.BadRequest(apperr.CodeValidation, "collector is required")
	}
	if err := s.st.Q.SetMetricsDestination(ctx, storegen.SetMetricsDestinationParams{
		Collector: req.Collector, Endpoint: req.Endpoint, KeyRef: req.KeyRef,
	}); err != nil {
		return api.MetricsDestination{}, apperr.Wrap(err)
	}
	return s.Destination(ctx)
}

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
			Name: r.Name, At: parseTime(r.At), SessionRef: r.SessionRef, Fields: fields,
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

func projectConsent(row storegen.Session) api.MetricsConsent {
	consent := api.MetricsConsent{Choice: api.MetricsChoice(row.MetricsConsent), ChosenBy: row.MetricsChosenBy}
	if row.MetricsChosenAt != nil {
		t := parseTime(*row.MetricsChosenAt)
		consent.ChosenAt = &t
	}
	return consent
}

func projectDestination(state storegen.MetricsState) api.MetricsDestination {
	return api.MetricsDestination{Collector: state.Collector, Endpoint: state.Endpoint, KeyRef: state.KeyRef}
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}

// catalogPoint mirrors the generated MetricsCatalog.Points element exactly.
type catalogPoint = struct {
	Category    api.MetricCategory `json:"category"`
	Description string             `json:"description"`
	Name        api.MetricName     `json:"name"`
}

// catalogPoints is the static transparency catalog: 16 gameplay, 7 learning and
// 4 setup points, matching api/components/schemas/metrics.yaml.
var catalogPoints = []catalogPoint{
	// Gameplay (16).
	{Category: api.MetricCategoryGameplay, Name: "session.created", Description: "A session was created (cluster path and hardening only)."},
	{Category: api.MetricCategoryGameplay, Name: "session.ended", Description: "A session ended (duration, player count, runs played)."},
	{Category: api.MetricCategoryGameplay, Name: "run.started", Description: "A run started (module, frame, flock size, modifiers)."},
	{Category: api.MetricCategoryGameplay, Name: "run.phase_changed", Description: "A run advanced to a new phase."},
	{Category: api.MetricCategoryGameplay, Name: "run.ended", Description: "A run ended (module, duration, outcome)."},
	{Category: api.MetricCategoryGameplay, Name: "module.completed", Description: "A module completed with its six dimension scores."},
	{Category: api.MetricCategoryGameplay, Name: "chaos.incident_fired", Description: "A chaos incident fired (layer, tier, severity)."},
	{Category: api.MetricCategoryGameplay, Name: "chaos.incident_contained", Description: "A chaos incident was contained (time to contain)."},
	{Category: api.MetricCategoryGameplay, Name: "goose.defeated", Description: "The goose was defeated (module, elapsed time)."},
	{Category: api.MetricCategoryGameplay, Name: "declaration.made", Description: "A declaration was made (kind only, never the text)."},
	{Category: api.MetricCategoryGameplay, Name: "hint.requested", Description: "A hint was requested (level, objective verb)."},
	{Category: api.MetricCategoryGameplay, Name: "honk.called", Description: "A honk was called."},
	{Category: api.MetricCategoryGameplay, Name: "honk.answered", Description: "A honk was answered (time to answer, cross-flock)."},
	{Category: api.MetricCategoryGameplay, Name: "ability.activated", Description: "A role ability was activated (kind)."},
	{Category: api.MetricCategoryGameplay, Name: "interference.flagged", Description: "Interference was flagged (kind, penalized)."},
	{Category: api.MetricCategoryGameplay, Name: "reset.performed", Description: "A reset was performed (run or cluster scope)."},
	// Learning (7).
	{Category: api.MetricCategoryLearning, Name: "badge.awarded", Description: "A badge was awarded (badge id, domain)."},
	{Category: api.MetricCategoryLearning, Name: "quiz.completed", Description: "A quiz was completed (phase, score)."},
	{Category: api.MetricCategoryLearning, Name: "comprehension.check_passed", Description: "A comprehension check passed (counts only)."},
	{Category: api.MetricCategoryLearning, Name: "mentorship.formed", Description: "A mentorship formed (cross-flock flag)."},
	{Category: api.MetricCategoryLearning, Name: "mentorship.handoff", Description: "A mentorship handoff occurred (cross-flock, objective verb)."},
	{Category: api.MetricCategoryLearning, Name: "concept.demonstrated", Description: "A concept was demonstrated (concept id, verification mode)."},
	{Category: api.MetricCategoryLearning, Name: "unlock.achieved", Description: "An unlock was achieved (gate)."},
	// Setup & environment (4).
	{Category: api.MetricCategorySetup, Name: "operator.setup", Description: "The operator was set up (cluster path, hardening, metrics choice)."},
	{Category: api.MetricCategorySetup, Name: "cli.session_join", Description: "A CLI joined the session (os, arch, version, tools present)."},
	{Category: api.MetricCategorySetup, Name: "readiness.completed", Description: "Readiness checks completed (check names only)."},
	{Category: api.MetricCategorySetup, Name: "provisioning.completed", Description: "Cluster provisioning completed (provider, outcome, duration)."},
}
