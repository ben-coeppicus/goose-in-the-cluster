package scenario

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// finalize awards badges for verified concepts and records personal bests.
func (e *Engine) finalize(ctx context.Context, run storegen.Run, _ module.Module) {
	// Take the final reading first: what slipped is named, nothing hard-fails (FR-34).
	if err := e.verifier.Settle(ctx, run.ID); err != nil {
		e.log.V(1).Info("settle objectives", "run", run.ID, "err", err.Error())
	}
	if e.chaos != nil {
		if err := e.chaos.Cleanup(ctx, run.ID); err != nil {
			e.log.V(1).Info("chaos cleanup", "run", run.ID, "err", err.Error())
		}
	}
	if e.badges != nil {
		if _, err := e.badges.AwardVerifiedPlayBadges(ctx, run.ID); err != nil {
			e.log.V(1).Info("award badges", "run", run.ID, "err", err.Error())
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	// Personal best from the flock score.
	if sb, err := e.scoring.Scoreboard(ctx, run.ID, e.runs.Weights(ctx, run)); err == nil {
		for _, ps := range sb.Players {
			_ = e.st.Q.UpsertPersonalBest(ctx, storegen.UpsertPersonalBestParams{
				PlayerID: ps.PlayerId, ModuleSlug: run.ModuleSlug, Score: float64(ps.Total),
				AchievedAt: now, RunID: &run.ID,
			})
			_ = e.st.Q.AddCareerPoints(ctx, storegen.AddCareerPointsParams{
				CareerPoints: int64(ps.Total / 10), GooseRank: rankForPoints(int(ps.Total)), ID: ps.PlayerId,
			})
		}
	}
	_ = e.st.Q.SetRunDebriefAvailable(ctx, storegen.SetRunDebriefAvailableParams{DebriefAvailable: 1, ID: run.ID})
}

func rankForPoints(total int) string {
	switch {
	case total >= 90:
		return "chief-goose"
	case total >= 75:
		return "principal-goose"
	case total >= 60:
		return "staff-goose"
	case total >= 45:
		return "senior-goose"
	case total >= 25:
		return "goose"
	case total >= 10:
		return "gosling"
	default:
		return "intern-goose"
	}
}
