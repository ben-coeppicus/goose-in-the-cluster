// Package scoring computes the six-dimension scoreboards (FR-30/70). Monitoring
// is the scoring authority (FR-31): raw dimension scores accrue from verified
// objectives and teamwork/learning signals; declarations alone never score.
// Host adjudication (FR-33) applies audited deltas. Objectives are scored, never
// pass/fail (FR-34).
package scoring

import (
	"context"
	"sort"
	"time"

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
	st  *store.Store
	bus *events.Bus
}

// New builds the scoring service.
func New(st *store.Store, bus *events.Bus) *Service { return &Service{st: st, bus: bus} }

// SetRaw sets a player's raw score for a dimension (0–100).
func (s *Service) SetRaw(ctx context.Context, runID, playerID string, dim api.ScoringDimension, raw float64) error {
	return apperr.Wrap(s.st.Q.UpsertScore(ctx, storegen.UpsertScoreParams{
		RunID: runID, PlayerID: playerID, Dimension: string(dim),
		Raw: clamp(raw), UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}))
}

// RecordDelta adjusts a raw score by delta, clamped to [0,100].
func (s *Service) RecordDelta(ctx context.Context, runID, playerID string, dim api.ScoringDimension, delta float64) error {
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
	return s.SetRaw(ctx, runID, playerID, dim, current+delta)
}

// Adjudicate applies host deltas with an audited reason (FR-33).
func (s *Service) Adjudicate(ctx context.Context, runID, playerID, authorID string, req api.ScoreAdjustmentRequest) error {
	for _, adj := range req.Adjustments {
		if err := s.RecordDelta(ctx, runID, playerID, adj.Dimension, float64(adj.Delta)); err != nil {
			return err
		}
		if _, err := s.st.Q.CreateScoreAdjustment(ctx, storegen.CreateScoreAdjustmentParams{
			ID: ids.New(), RunID: runID, PlayerID: playerID, Dimension: string(adj.Dimension),
			Delta: float64(adj.Delta), Reason: req.Reason, AuthorID: authorID,
			At: time.Now().UTC().Format(time.RFC3339),
		}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}

// Scoreboard renders the live flock + per-player scoreboard using weights.
func (s *Service) Scoreboard(ctx context.Context, runID string, weights map[string]float64) (api.Scoreboard, error) {
	rows, err := s.st.Q.ListScoresByRun(ctx, runID)
	if err != nil {
		return api.Scoreboard{}, apperr.Wrap(err)
	}
	byPlayer := map[string]map[string]float64{}
	for _, r := range rows {
		if byPlayer[r.PlayerID] == nil {
			byPlayer[r.PlayerID] = map[string]float64{}
		}
		byPlayer[r.PlayerID][r.Dimension] = r.Raw
	}
	// Adjustments are already folded into raw via RecordDelta; nothing extra.

	runPlayers, err := s.st.Q.ListRunPlayers(ctx, runID)
	if err != nil {
		return api.Scoreboard{}, apperr.Wrap(err)
	}
	sb := api.Scoreboard{RunId: runID, UpdatedAt: time.Now().UTC(), Players: []api.PlayerScore{}}
	flockDims := map[string]float64{}
	for _, rp := range runPlayers {
		pl, perr := s.st.Q.GetPlayer(ctx, rp.PlayerID)
		if perr != nil {
			continue
		}
		ps := api.PlayerScore{PlayerId: rp.PlayerID, DisplayName: pl.DisplayName, Dimensions: []api.DimensionScore{}}
		role := api.RoleId(rp.Role)
		ps.Role = &role
		hints := int(rp.HintsUsed)
		ps.HintsUsed = &hints
		total := 0.0
		for _, dim := range Dimensions {
			raw := byPlayer[rp.PlayerID][string(dim)]
			w := weights[string(dim)]
			weighted := raw * w
			ps.Dimensions = append(ps.Dimensions, api.DimensionScore{
				Dimension: dim, Raw: float32(raw), Weight: float32(w), Weighted: float32(weighted),
			})
			total += weighted
			flockDims[string(dim)] += raw
		}
		ps.Total = float32(total)
		sb.Players = append(sb.Players, ps)
	}
	// Rank players by total (desc).
	sort.SliceStable(sb.Players, func(i, j int) bool { return sb.Players[i].Total > sb.Players[j].Total })
	for i := range sb.Players {
		rank := i + 1
		sb.Players[i].Rank = &rank
	}
	// Flock score = mean of player raws per dimension.
	n := float64(len(sb.Players))
	if n == 0 {
		n = 1
	}
	sb.Flock = api.FlockScore{Dimensions: []api.DimensionScore{}}
	ftotal := 0.0
	for _, dim := range Dimensions {
		raw := flockDims[string(dim)] / n
		w := weights[string(dim)]
		weighted := raw * w
		sb.Flock.Dimensions = append(sb.Flock.Dimensions, api.DimensionScore{
			Dimension: dim, Raw: float32(raw), Weight: float32(w), Weighted: float32(weighted),
		})
		ftotal += weighted
	}
	sb.Flock.Total = float32(ftotal)
	return sb, nil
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
