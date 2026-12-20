package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/dbx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// snapshotTrailLimit caps how many replay entries a snapshot carries.
const snapshotTrailLimit = 2000

// Snapshot exports full resumable run state for multi-day epics (FR-39/107).
func (s *Service) Snapshot(ctx context.Context, runID string) (api.RunSnapshot, error) {
	run, err := s.Get(ctx, runID, httpx.Principal{Kind: api.PrincipalHost})
	if err != nil {
		return api.RunSnapshot{}, err
	}
	snap := api.RunSnapshot{Run: run, ExportedAt: time.Now().UTC()}
	// The replay audit trail travels with the snapshot (FR-32).
	if trail, terr := s.Replay(ctx, runID, "", snapshotTrailLimit); terr == nil && len(trail.Items) > 0 {
		snap.Trail = &trail.Items
	}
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
	m, err := s.content.InternalModule(ctx, src.ModuleSlug)
	if err != nil {
		return api.Run{}, apperr.NotFound("module-not-found", "the snapshot's module is not installed: "+src.ModuleSlug)
	}
	now := time.Now().UTC()
	// Elapsed play time is preserved so escalation tiers and time pressure
	// continue from where the table left off rather than restarting.
	started := now.Add(-snap.ExportedAt.Sub(src.StartedAt))
	if started.After(now) || src.StartedAt.IsZero() {
		started = now
	}
	run, err := s.st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: ptr.Deref(src.FlockId), ModuleSlug: src.ModuleSlug, ModuleTitle: src.ModuleTitle,
		Frame: string(src.Frame), Phase: string(src.Phase), StartedAt: started.Format(time.RFC3339),
		Solo:     dbx.BoolInt[int64](src.Settings.Solo),
		Settings: jsonx.ToString(src.Settings), Chaos: "{}", DirectorState: "{}",
		CampaignSlug: src.CampaignSlug, ChapterID: src.ChapterId, NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: jsonx.ToString(m.Chaos.Packs), StoryCursor: "{}",
	})
	if err != nil {
		return api.Run{}, apperr.Wrap(err)
	}
	if err := s.restoreEngines(ctx, run.ID, m, src); err != nil {
		return api.Run{}, err
	}
	for _, o := range src.Objectives {
		_, _ = s.st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
			ID: o.Id, RunID: run.ID, Title: o.Title, Description: ptr.Deref(o.Description),
			Verb: string(o.Verb), Verification: string(o.Verification), State: string(o.State),
			Progress: float64(o.Progress), Weight: float64(o.Weight), Scope: string(o.Scope),
			AssigneePlayerID: o.AssigneePlayerId, Concepts: jsonx.ToString(o.Concepts),
			Secret: dbx.BoolInt[int64](o.Secret), CheckSpec: "{}",
		})
	}
	if snap.CampaignState != nil {
		cs := snap.CampaignState
		_, _ = s.st.Q.UpsertCampaignState(ctx, storegen.UpsertCampaignStateParams{
			CampaignSlug: cs.CampaignSlug, CurrentChapterID: cs.CurrentChapterId,
			CompletedChapterIds: jsonx.ToString(cs.CompletedChapterIds), Scars: jsonx.ToString(cs.Scars),
			Standings: jsonx.ToString(cs.Standings), PlotThreads: jsonx.ToString(cs.PlotThreads),
			Cliffhanger: cs.Cliffhanger, UpdatedAt: now.Format(time.RFC3339),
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

// restoreEngines re-arms the story and chaos engines for a resumed run: beats
// are staged again, the cursor and chaos tier/budget come back from the
// snapshot, so the goose picks up where it stopped instead of going quiet.
func (s *Service) restoreEngines(ctx context.Context, runID string, m module.Module, src api.Run) error {
	if err := s.story.InitBeats(ctx, runID, m); err != nil {
		return err
	}
	if src.CurrentBeatId != nil {
		_ = s.st.Q.SetRunCurrentBeat(ctx, storegen.SetRunCurrentBeatParams{CurrentBeatID: src.CurrentBeatId, NarratorMood: "calm", ID: runID})
	}
	if err := s.chaos.Init(ctx, runID, m); err != nil {
		return err
	}
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.Wrap(err)
	}
	var cs api.ChaosState
	var ds chaos.DirectorState
	_ = jsonx.Unmarshal(row.Chaos, &cs)
	_ = jsonx.Unmarshal(row.DirectorState, &ds)
	if src.Chaos.Tier > 0 {
		cs.Tier, ds.LastTier = src.Chaos.Tier, src.Chaos.Tier
	}
	cs.BudgetRemaining = src.Chaos.BudgetRemaining
	ds.Budget = ds.MaxBudget * src.Chaos.BudgetRemaining / 100
	if src.Chaos.DirectorMode != "" {
		cs.DirectorMode = src.Chaos.DirectorMode
	}
	return apperr.Wrap(s.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: jsonx.ToString(cs), DirectorState: jsonx.ToString(ds), ID: runID,
	}))
}
