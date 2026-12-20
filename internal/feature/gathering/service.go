// Package gathering owns the co-op gathering ruleset (modes.md rules 3–6):
// shared-fate objectives, the honk (a call for aid), mutual-aid scoring,
// accident-vs-grief adjudication of interference flags, and host penalties.
// Any flock may honk; answering with another flock is scored teamwork, and a
// flock that never answers loses teamwork points at the debrief. Scoring flows
// through the Scorer so the engine's six dimensions stay the single authority.
package gathering

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Scorer is the slice of the scoring service the gathering rules need.
type Scorer interface {
	RecordDelta(ctx context.Context, runID, playerID string, dim api.ScoringDimension, delta float64) error
}

// Option customises a Service.
type Option func(*Service)

// WithScorer wires teamwork scoring. Without it the service still records and
// broadcasts honks and flags (useful for tests and minimal deployments).
func WithScorer(sc Scorer) Option { return func(s *Service) { s.scorer = sc } }

// Service records honks, interference flags, rulings and host penalties.
type Service struct {
	st     *store.Store
	bus    *events.Bus
	scorer Scorer
}

// New builds the gathering service.
func New(st *store.Store, bus *events.Bus, opts ...Option) *Service {
	s := &Service{st: st, bus: bus}
	for _, o := range opts {
		o(s)
	}
	return s
}
