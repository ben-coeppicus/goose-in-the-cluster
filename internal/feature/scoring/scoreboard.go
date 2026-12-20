package scoring

import (
	"context"
	"sort"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Scoreboard renders the live flock + per-player scoreboard using weights.
func (s *Service) Scoreboard(ctx context.Context, runID string, weights map[string]float64) (api.Scoreboard, error) {
	// Derive every dimension from current evidence before rendering, so every
	// reader (SSE, dashboards, debrief) sees the same up-to-date numbers.
	s.Recompute(ctx, runID)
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
