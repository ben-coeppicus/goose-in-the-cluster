package gathering

import (
	"context"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// awardFlock applies a teamwork delta to every member of the flock that plays
// in its active run. It returns how many players were scored; with no scorer,
// no active run or no seated members it is a no-op.
func (s *Service) awardFlock(ctx context.Context, flockID string, delta float64) int {
	if s.scorer == nil || flockID == "" {
		return 0
	}
	flock, err := s.st.Q.GetFlock(ctx, flockID)
	if err != nil || flock.ActiveRunID == nil {
		return 0
	}
	return s.awardRun(ctx, *flock.ActiveRunID, flockID, delta)
}

// awardRun scores the members of flockID that are seated in runID.
func (s *Service) awardRun(ctx context.Context, runID, flockID string, delta float64) int {
	members, err := s.st.Q.ListPlayersByFlock(ctx, &flockID)
	if err != nil {
		return 0
	}
	seated := map[string]bool{}
	if rps, rerr := s.st.Q.ListRunPlayers(ctx, runID); rerr == nil {
		for _, rp := range rps {
			seated[rp.PlayerID] = true
		}
	}
	n := 0
	for _, m := range members {
		if !seated[m.ID] {
			continue
		}
		if err := s.scorer.RecordDelta(ctx, runID, m.ID, api.ScoringDimensionTeamwork, delta); err == nil {
			n++
		}
	}
	return n
}

// awardPlayer applies a teamwork delta to one player in their flock's active run.
func (s *Service) awardPlayer(ctx context.Context, playerID string, delta float64) bool {
	if s.scorer == nil {
		return false
	}
	pl, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil || pl.FlockID == nil {
		return false
	}
	flock, err := s.st.Q.GetFlock(ctx, *pl.FlockID)
	if err != nil || flock.ActiveRunID == nil {
		return false
	}
	return s.scorer.RecordDelta(ctx, *flock.ActiveRunID, playerID, api.ScoringDimensionTeamwork, delta) == nil
}
