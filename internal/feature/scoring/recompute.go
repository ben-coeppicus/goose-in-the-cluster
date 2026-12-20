package scoring

import (
	"context"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Recompute derives all six dimensions (FR-30) for every player in the run from
// monitored evidence and stores them (FR-31). Audited adjustments — host
// adjudication and system deltas — are added on top of the derived base, then
// the result is clamped to 0–100 (FR-70). Best-effort and idempotent: a run
// that cannot be read leaves stored scores untouched.
func (s *Service) Recompute(ctx context.Context, runID string) {
	run, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return
	}
	ev, err := s.runEvidence(ctx, run)
	if err != nil {
		return
	}
	players, err := s.st.Q.ListRunPlayers(ctx, runID)
	if err != nil {
		return
	}
	adj := s.adjustmentTotals(ctx, runID)
	rc := s.loadContext(ctx, run)
	for _, rp := range players {
		pe := s.playerEvidence(ctx, rc, rp)
		base := map[api.ScoringDimension]float64{
			api.ScoringDimensionSpeed:       SpeedScore(ev),
			api.ScoringDimensionCorrectness: verifiedFraction(ev.Objectives) * 100,
			api.ScoringDimensionCost:        CostScore(ev),
			api.ScoringDimensionStyle:       StyleScore(ev, pe),
			api.ScoringDimensionLearning:    LearningScore(pe),
			api.ScoringDimensionTeamwork:    TeamworkScore(ev, pe),
		}
		for dim, v := range base {
			_ = s.SetRaw(ctx, runID, rp.PlayerID, dim, v+adj[adjKey{rp.PlayerID, dim}])
		}
	}
}

type adjKey struct {
	player string
	dim    api.ScoringDimension
}

// adjustmentTotals sums the audited deltas per player and dimension.
func (s *Service) adjustmentTotals(ctx context.Context, runID string) map[adjKey]float64 {
	out := map[adjKey]float64{}
	rows, _ := s.st.Q.ListScoreAdjustments(ctx, runID)
	for _, r := range rows {
		out[adjKey{r.PlayerID, api.ScoringDimension(r.Dimension)}] += r.Delta
	}
	return out
}
