package players

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Service) badges(ctx context.Context, playerID string) []api.BadgeAward {
	rows, err := s.st.Q.ListBadgeAwards(ctx, playerID)
	if err != nil {
		return nil
	}
	out := make([]api.BadgeAward, 0, len(rows))
	for _, r := range rows {
		b := api.BadgeAward{BadgeId: r.BadgeID, AwardedAt: timex.Parse(r.AwardedAt), RunId: r.RunID}
		if ev := jsonx.Strings(r.Evidence); len(ev) > 0 {
			b.Evidence = &ev
		}
		out = append(out, b)
	}
	return out
}

func (s *Service) bests(ctx context.Context, playerID string) []api.PersonalBest {
	rows, err := s.st.Q.ListPersonalBests(ctx, playerID)
	if err != nil {
		return nil
	}
	out := make([]api.PersonalBest, 0, len(rows))
	for _, r := range rows {
		out = append(out, api.PersonalBest{
			ModuleSlug: r.ModuleSlug, Score: float32(r.Score), AchievedAt: timex.Parse(r.AchievedAt), RunId: r.RunID,
		})
	}
	return out
}

func (s *Service) secrets(ctx context.Context, playerID string) []api.SecretObjective {
	// Secret objectives are objectives with secret=1 assigned to this player.
	out := []api.SecretObjective{}
	runs, err := s.st.Q.ListRuns(ctx)
	if err != nil {
		return out
	}
	for _, run := range runs {
		objs, oerr := s.st.Q.ListSecretObjectivesByPlayer(ctx, storegen.ListSecretObjectivesByPlayerParams{
			RunID: run.ID, AssigneePlayerID: &playerID,
		})
		if oerr != nil {
			continue
		}
		for _, o := range objs {
			out = append(out, api.SecretObjective{
				Id: o.ID, Title: o.Title, Description: o.Description,
				Progress: float32(o.Progress), Revealed: o.State == string(api.ObjectiveStateVerified),
			})
		}
	}
	return out
}

func joinLines(in []string) string {
	out := ""
	for _, l := range in {
		out += "- " + l + "\n"
	}
	return out
}
