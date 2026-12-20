package runs

import (
	"context"
	"fmt"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Debrief builds the after-action report (FR-50): objectives tallied, lessons,
// badges, scores. No hard fail — endings reflect what happened (FR-34).
func (s *Service) Debrief(ctx context.Context, runID, scope, playerID string) (api.Debrief, error) {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.Debrief{}, apperr.NotFound("run-not-found", "no such run")
	}
	objectives, _ := s.st.Q.ListObjectivesByRun(ctx, runID)
	sections := []api.DebriefSection{}
	lessons := []string{}
	verified := 0
	for _, o := range objectives {
		if o.Secret != 0 {
			continue
		}
		if o.State == string(api.ObjectiveStateVerified) {
			verified++
		}
		oid := o.ID
		sections = append(sections, api.DebriefSection{
			Title: o.Title, Body: debriefBody(o), ObjectiveIds: &[]string{oid},
		})
		lessons = append(lessons, jsonx.Strings(o.Concepts)...)
	}
	summaryLine := api.NarratorLine{
		Id: ids.New(), Speaker: api.NarratorLineSpeakerHonkbert, At: time.Now().UTC(),
		Tone: api.NarratorToneWarm,
		Text: fmt.Sprintf("The flock verified %d of %d objectives. Every run ends in lessons — the cluster remembers.", verified, len(objectives)),
	}
	d := api.Debrief{
		RunId: runID, Scope: api.DebriefScope(scope), GeneratedAt: time.Now().UTC(),
		Summary: summaryLine, Sections: sections, Lessons: dedupe(lessons),
	}
	if scope == "player" && playerID != "" {
		d.PlayerId = &playerID
		badges := s.playerBadges(ctx, playerID)
		d.Badges = &badges
	}
	weights := s.Weights(ctx, row)
	if sb, serr := s.scoring.Scoreboard(ctx, runID, weights); serr == nil {
		d.Scoreboard = &sb
	}
	return d, nil
}

func debriefBody(o storegen.Objective) string {
	switch o.State {
	case string(api.ObjectiveStateVerified):
		return "Verified against real cluster state. " + o.Description
	case string(api.ObjectiveStatePartial):
		return "Partially met — the fix held in part. " + o.Description
	case string(api.ObjectiveStateMissed):
		return "Slipped this time — here's what to try next. " + o.Description
	default:
		return "Still open at the reckoning. " + o.Description
	}
}

func (s *Service) playerBadges(ctx context.Context, playerID string) []api.BadgeAward {
	rows, err := s.st.Q.ListBadgeAwards(ctx, playerID)
	if err != nil {
		return nil
	}
	out := make([]api.BadgeAward, 0, len(rows))
	for _, r := range rows {
		out = append(out, api.BadgeAward{BadgeId: r.BadgeID, AwardedAt: timex.Parse(r.AwardedAt), RunId: r.RunID})
	}
	return out
}
