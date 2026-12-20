package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Debrief composes the end-of-run debrief from what monitoring verified: an
// honest ending, what slipped and why, the goose's night, the replay trail and
// (per player) badges and the score chase (FR-32/34/44).
func (s *Service) Debrief(ctx context.Context, runID, scope, playerID string) (api.Debrief, error) {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.Debrief{}, apperr.NotFound("run-not-found", "no such run")
	}
	all, _ := s.st.Q.ListObjectivesByRun(ctx, runID)
	in := debriefInput{Defeated: directorDefeated(row.DirectorState)}
	for _, o := range all {
		if o.Secret == 0 {
			in.Objectives = append(in.Objectives, o)
		}
	}
	in.Alerts, _ = s.st.Q.ListChaosAlerts(ctx, runID)
	if n, terr := s.st.Q.NextTrailSeq(ctx, runID); terr == nil {
		in.TrailLen = int(n) - 1
	}

	sections := []api.DebriefSection{}
	lessons := []string{}
	for _, o := range in.Objectives {
		sections = append(sections, objectiveSection(o))
		lessons = append(lessons, jsonx.Strings(o.Concepts)...)
	}
	for _, extra := range []*api.DebriefSection{slippedSection(in.Objectives), gooseSection(in.Alerts, in.Defeated), trailSection(in.TrailLen)} {
		if extra != nil {
			sections = append(sections, *extra)
		}
	}
	d := api.Debrief{
		RunId: runID, Scope: api.DebriefScope(scope), GeneratedAt: time.Now().UTC(),
		Summary: api.NarratorLine{
			Id: ids.New(), Speaker: api.NarratorLineSpeakerHonkbert, At: time.Now().UTC(),
			Tone: api.NarratorToneWarm, Text: summaryText(in),
		},
		Lessons: dedupe(lessons),
	}
	if sb, serr := s.scoring.Scoreboard(ctx, runID, s.Weights(ctx, row)); serr == nil {
		d.Scoreboard = &sb
	}
	if scope == "player" && playerID != "" {
		d.PlayerId = &playerID
		badges := s.playerBadges(ctx, playerID)
		d.Badges = &badges
		if chase := s.scoreChase(ctx, row, playerID, d.Scoreboard); chase != nil {
			sections = append(sections, *chase)
		}
	}
	d.Sections = sections
	return d, nil
}

// directorDefeated reads the goose-defeated flag from the director state.
func directorDefeated(raw string) bool {
	var ds struct {
		Defeated bool `json:"defeated"`
	}
	_ = jsonx.Unmarshal(raw, &ds)
	return ds.Defeated
}

// scoreChase compares the player's score here with their personal best.
func (s *Service) scoreChase(ctx context.Context, row storegen.Run, playerID string, sb *api.Scoreboard) *api.DebriefSection {
	if sb == nil {
		return nil
	}
	score := -1.0
	for _, p := range sb.Players {
		if p.PlayerId == playerID {
			score = float64(p.Total)
		}
	}
	bests, err := s.st.Q.ListPersonalBests(ctx, playerID)
	if err != nil || score < 0 {
		return nil
	}
	for _, b := range bests {
		if b.ModuleSlug == row.ModuleSlug {
			sec := scoreChaseSection(score, b.Score, b.RunID != nil && *b.RunID == row.ID)
			return &sec
		}
	}
	return nil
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
