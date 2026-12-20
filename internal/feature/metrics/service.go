// Package metrics implements anonymous usage metrics (FR-52). Consent is a
// forced binary choice (yes/no, no default) that lives on the session row and
// gates all collection. The public catalog is the transparency contract: every
// point that may ever be sent. The destination is runtime-pluggable (pkg/metrics)
// and points are anonymous only — never personal identifiers. The reference
// ingest endpoint dedups batches by batchId.
package metrics

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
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
		t := timex.Parse(*state.LastSendAt)
		status.LastSendAt = &t
	}
	return status, nil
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

func projectConsent(row storegen.Session) api.MetricsConsent {
	consent := api.MetricsConsent{Choice: api.MetricsChoice(row.MetricsConsent), ChosenBy: row.MetricsChosenBy}
	if row.MetricsChosenAt != nil {
		t := timex.Parse(*row.MetricsChosenAt)
		consent.ChosenAt = &t
	}
	return consent
}

func projectDestination(state storegen.MetricsState) api.MetricsDestination {
	return api.MetricsDestination{Collector: state.Collector, Endpoint: state.Endpoint, KeyRef: state.KeyRef}
}
