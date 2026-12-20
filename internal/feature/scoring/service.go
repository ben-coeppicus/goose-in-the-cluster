// Package scoring computes the six-dimension scoreboards (FR-30/70). Monitoring
// is the scoring authority (FR-31): raw dimension scores accrue from verified
// objectives and teamwork/learning signals; declarations alone never score.
// Host adjudication (FR-33) applies audited deltas. Objectives are scored, never
// pass/fail (FR-34).
package scoring

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Dimensions in stable order.
var Dimensions = []api.ScoringDimension{
	api.ScoringDimensionSpeed, api.ScoringDimensionCorrectness, api.ScoringDimensionCost,
	api.ScoringDimensionStyle, api.ScoringDimensionLearning, api.ScoringDimensionTeamwork,
}

// Service accrues and renders scores.
type Service struct {
	st      *store.Store
	bus     *events.Bus
	content *content.Service
}

// New builds the scoring service.
func New(st *store.Store, bus *events.Bus) *Service {
	return &Service{st: st, bus: bus, content: content.New(st)}
}

// SetRaw sets a player's raw score for a dimension (0–100).
func (s *Service) SetRaw(ctx context.Context, runID, playerID string, dim api.ScoringDimension, raw float64) error {
	return apperr.Wrap(s.st.Q.UpsertScore(ctx, storegen.UpsertScoreParams{
		RunID: runID, PlayerID: playerID, Dimension: string(dim),
		Raw: clamp(raw), UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}))
}

// RecordDelta applies an automatic (system) delta, clamped to [0,100], and
// records it in the adjustment audit so a later recompute keeps it (FR-32).
func (s *Service) RecordDelta(ctx context.Context, runID, playerID string, dim api.ScoringDimension, delta float64) error {
	return s.applyDelta(ctx, runID, playerID, dim, delta, "automatic", "system")
}

// Adjudicate applies host deltas with an audited reason (FR-33).
func (s *Service) Adjudicate(ctx context.Context, runID, playerID, authorID string, req api.ScoreAdjustmentRequest) error {
	for _, adj := range req.Adjustments {
		if err := s.applyDelta(ctx, runID, playerID, adj.Dimension, float64(adj.Delta), req.Reason, authorID); err != nil {
			return err
		}
	}
	return nil
}

// applyDelta moves a raw score and writes the audit row. Recompute re-adds the
// audited deltas on top of the freshly derived base, so adjustments are never
// lost when evidence changes.
func (s *Service) applyDelta(ctx context.Context, runID, playerID string, dim api.ScoringDimension, delta float64, reason, author string) error {
	rows, err := s.st.Q.ListScoresByPlayer(ctx, storegen.ListScoresByPlayerParams{RunID: runID, PlayerID: playerID})
	if err != nil {
		return apperr.Wrap(err)
	}
	current := 0.0
	for _, r := range rows {
		if r.Dimension == string(dim) {
			current = r.Raw
		}
	}
	if err := s.SetRaw(ctx, runID, playerID, dim, current+delta); err != nil {
		return err
	}
	_, err = s.st.Q.CreateScoreAdjustment(ctx, storegen.CreateScoreAdjustmentParams{
		ID: ids.New(), RunID: runID, PlayerID: playerID, Dimension: string(dim),
		Delta: delta, Reason: reason, AuthorID: author, At: time.Now().UTC().Format(time.RFC3339),
	})
	return apperr.Wrap(err)
}

// EmitScoreUpdate publishes a score.update event with the full scoreboard.
func (s *Service) EmitScoreUpdate(ctx context.Context, runID string, sb api.Scoreboard) {
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "score.update", RunID: runID, Actor: "system",
		Payload: api.ScoreUpdatePayload{Scoreboard: sb},
	})
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
