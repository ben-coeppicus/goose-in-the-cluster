package dashboards

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Alerts lists a run's chaos alert feed.
func (s *Service) Alerts(ctx context.Context, runID string) ([]api.ChaosAlert, error) {
	rows, err := s.st.Q.ListChaosAlerts(ctx, runID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.ChaosAlert, 0, len(rows))
	for _, r := range rows {
		out = append(out, projectAlert(r))
	}
	return out, nil
}

// Leaderboard builds a session or local leaderboard from personal bests (FR-71).
func (s *Service) Leaderboard(ctx context.Context, scope, moduleSlug string, limit int) (api.Leaderboard, error) {
	players, err := s.st.Q.ListPlayers(ctx)
	if err != nil {
		return api.Leaderboard{}, apperr.Wrap(err)
	}
	entries := []api.LeaderboardEntry{}
	for _, pl := range players {
		bests, berr := s.st.Q.ListPersonalBests(ctx, pl.ID)
		if berr != nil {
			continue
		}
		for _, b := range bests {
			if moduleSlug != "" && b.ModuleSlug != moduleSlug {
				continue
			}
			entries = append(entries, api.LeaderboardEntry{
				PlayerId: &pl.ID, DisplayName: pl.DisplayName, ModuleSlug: b.ModuleSlug,
				Score: float32(b.Score), AchievedAt: timex.Parse(b.AchievedAt), RunId: b.RunID,
			})
		}
	}
	// Sort by score desc, assign ranks.
	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[j].Score > entries[i].Score {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}
	for i := range entries {
		entries[i].Rank = i + 1
	}
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	lb := api.Leaderboard{Scope: api.LeaderboardScope(scope), Items: entries}
	if moduleSlug != "" {
		lb.ModuleSlug = &moduleSlug
	}
	return lb, nil
}
