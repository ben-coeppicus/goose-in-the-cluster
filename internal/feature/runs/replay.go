package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Replay reconstructs the audit trail from the event log (FR-32).
func (s *Service) Replay(ctx context.Context, runID, cursor string, limit int) (api.ReplayTrail, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.ReplayTrail{}, apperr.NotFound("run-not-found", "no such run")
	}
	rows, err := s.st.Q.ListEventsByRunAfter(ctx, storegen.ListEventsByRunAfterParams{
		RunID: &runID, ID: cursor, Limit: int64(limit),
	})
	if err != nil {
		return api.ReplayTrail{}, apperr.Wrap(err)
	}
	items := make([]api.ReplayEntry, 0, len(rows))
	for i, r := range rows {
		entry := api.ReplayEntry{
			Seq: i, EventId: r.ID, Type: api.EventType(r.Type), Time: parseTime(r.Time),
		}
		actor := r.Actor
		entry.Actor = &actor
		var data map[string]any
		if json.Unmarshal([]byte(r.Payload), &data) == nil {
			entry.Data = &data
		}
		items = append(items, entry)
	}
	var next *string
	if len(rows) == limit && len(rows) > 0 {
		next = &rows[len(rows)-1].ID
	}
	return api.ReplayTrail{RunId: runID, Items: items, NextCursor: next}, nil
}

// Trail returns the monitoring-attributed action trail. Race frames hide actors
// live; players unmask them during play (FR-28).
func (s *Service) Trail(ctx context.Context, runID string, offset, limit int, p httpx.Principal) (api.Trail, error) {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.Trail{}, apperr.NotFound("run-not-found", "no such run")
	}
	rows, err := s.st.Q.ListTrailEntries(ctx, storegen.ListTrailEntriesParams{
		RunID: runID, Limit: int64(limit), Offset: int64(offset),
	})
	if err != nil {
		return api.Trail{}, apperr.Wrap(err)
	}
	hideActors := row.Frame == string(api.FrameRace) && !p.IsHost()
	items := make([]api.TrailEntry, 0, len(rows))
	for _, r := range rows {
		e := api.TrailEntry{
			Seq: int(r.Seq), Time: parseTime(r.Time), Action: r.Action,
			Attribution: api.TrailAttribution(r.Attribution), ResourceRef: strPtr(r.ResourceRef),
			ActorFlockId: r.ActorFlockID,
		}
		if r.ActorPlayerID != nil && (!hideActors || r.Attribution != "hidden") {
			e.ActorPlayerId = r.ActorPlayerID
		}
		cf := r.CrossFlock != 0
		e.CrossFlock = &cf
		items = append(items, e)
	}
	return api.Trail{RunId: runID, Items: items, NextCursor: httpx.SeqCursor(offset, len(rows), limit)}, nil
}

// Unmask deduces a hidden actor; a correct unmask scores (FR-28).
func (s *Service) Unmask(ctx context.Context, runID string, seq int, req api.UnmaskRequest) (api.UnmaskResult, error) {
	r, err := s.st.Q.GetTrailEntry(ctx, storegen.GetTrailEntryParams{RunID: runID, Seq: int64(seq)})
	if err != nil {
		return api.UnmaskResult{}, apperr.NotFound("trail-not-found", "no such trail entry")
	}
	correct := r.ActorPlayerID != nil && *r.ActorPlayerID == req.SuspectPlayerId
	if correct {
		_ = s.st.Q.UnmaskTrailEntry(ctx, storegen.UnmaskTrailEntryParams{RunID: runID, Seq: int64(seq)})
		r.Attribution = "unmasked"
	}
	entry := api.TrailEntry{
		Seq: int(r.Seq), Time: parseTime(r.Time), Action: r.Action,
		Attribution: api.TrailAttribution(r.Attribution), ResourceRef: strPtr(r.ResourceRef),
		ActorFlockId: r.ActorFlockID, ActorPlayerId: r.ActorPlayerID,
	}
	res := api.UnmaskResult{Correct: correct, Entry: entry}
	if correct {
		pts := float32(5)
		res.PointsAwarded = &pts
		_ = s.scoring.RecordDelta(ctx, runID, req.SuspectPlayerId, api.ScoringDimensionLearning, 2)
	}
	return res, nil
}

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

// Snapshot exports full resumable run state for multi-day epics (FR-39/107).
func (s *Service) Snapshot(ctx context.Context, runID string) (api.RunSnapshot, error) {
	run, err := s.Get(ctx, runID, httpx.Principal{Kind: api.PrincipalHost})
	if err != nil {
		return api.RunSnapshot{}, err
	}
	snap := api.RunSnapshot{Run: run, ExportedAt: time.Now().UTC()}
	cursor := run.CurrentBeatId
	snap.StoryCursor = cursor
	if run.CampaignSlug != nil {
		if st, serr := s.st.Q.GetCampaignState(ctx, *run.CampaignSlug); serr == nil {
			cs := projectCampaignState(st)
			snap.CampaignState = &cs
		}
	}
	return snap, nil
}

// ResumeFromSnapshot restores a snapshot into a fresh run (host).
func (s *Service) ResumeFromSnapshot(ctx context.Context, req api.RunResumeRequest) (api.Run, error) {
	snap := req.Snapshot
	src := snap.Run
	now := time.Now().UTC().Format(time.RFC3339)
	run, err := s.st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: deref(src.FlockId), ModuleSlug: src.ModuleSlug, ModuleTitle: src.ModuleTitle,
		Frame: string(src.Frame), Phase: string(src.Phase), StartedAt: now, Solo: boolInt(src.Settings.Solo),
		Settings: jsonx.ToString(src.Settings), Chaos: jsonx.ToString(src.Chaos), DirectorState: "{}",
		CampaignSlug: src.CampaignSlug, ChapterID: src.ChapterId, NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		return api.Run{}, apperr.Wrap(err)
	}
	for _, o := range src.Objectives {
		_, _ = s.st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
			ID: o.Id, RunID: run.ID, Title: o.Title, Description: deref(o.Description),
			Verb: string(o.Verb), Verification: string(o.Verification), State: string(o.State),
			Progress: float64(o.Progress), Weight: float64(o.Weight), Scope: string(o.Scope),
			AssigneePlayerID: o.AssigneePlayerId, Concepts: jsonx.ToString(o.Concepts),
			Secret: boolInt(o.Secret), CheckSpec: "{}",
		})
	}
	if snap.CampaignState != nil {
		cs := snap.CampaignState
		_, _ = s.st.Q.UpsertCampaignState(ctx, storegen.UpsertCampaignStateParams{
			CampaignSlug: cs.CampaignSlug, CurrentChapterID: cs.CurrentChapterId,
			CompletedChapterIds: jsonx.ToString(cs.CompletedChapterIds), Scars: jsonx.ToString(cs.Scars),
			Standings: jsonx.ToString(cs.Standings), PlotThreads: jsonx.ToString(cs.PlotThreads),
			Cliffhanger: cs.Cliffhanger, UpdatedAt: now,
		})
	}
	return s.Get(ctx, run.ID, httpx.Principal{Kind: api.PrincipalHost})
}

// Compare builds side-by-side parallel-run scoreboards.
func (s *Service) Compare(ctx context.Context, runIDs []string) (api.RunCompare, error) {
	cmp := api.RunCompare{}
	for _, id := range runIDs {
		row, err := s.st.Q.GetRun(ctx, id)
		if err != nil {
			continue
		}
		sb, _ := s.scoring.Scoreboard(ctx, id, s.Weights(ctx, row))
		cmp.Runs = append(cmp.Runs, struct {
			FlockName  *string        `json:"flockName,omitempty"`
			ModuleSlug api.Slug       `json:"moduleSlug"`
			RunId      api.ULID       `json:"runId"`
			Scoreboard api.Scoreboard `json:"scoreboard"`
		}{RunId: id, ModuleSlug: row.ModuleSlug, Scoreboard: sb})
	}
	return cmp, nil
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
		out = append(out, api.BadgeAward{BadgeId: r.BadgeID, AwardedAt: parseTime(r.AwardedAt), RunId: r.RunID})
	}
	return out
}

func projectCampaignState(st storegen.CampaignState) api.CampaignState {
	cs := api.CampaignState{
		CampaignSlug: st.CampaignSlug, CurrentChapterId: st.CurrentChapterID,
		PlotThreads: jsonx.Strings(st.PlotThreads),
	}
	if completed := jsonx.Strings(st.CompletedChapterIds); len(completed) > 0 {
		slugs := make([]api.Slug, 0, len(completed))
		slugs = append(slugs, completed...)
		cs.CompletedChapterIds = &slugs
	}
	var scars []api.Scar
	_ = jsonx.Unmarshal(st.Scars, &scars)
	cs.Scars = scars
	var standings api.Standings
	_ = jsonx.Unmarshal(st.Standings, &standings)
	cs.Standings = standings
	if st.Cliffhanger != nil {
		cs.Cliffhanger = st.Cliffhanger
	}
	return cs
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
