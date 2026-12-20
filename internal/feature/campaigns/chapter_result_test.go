package campaigns

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// finishedDay seeds a campaign run in the debrief with one verified and one
// missed objective, an uncontained goose incident and a player score.
func finishedDay(t *testing.T, st *store.Store, ctx context.Context, chapter string) (storegen.Run, storegen.Player) {
	t.Helper()
	flock := testutil.SeedFlock(t, st, "flock-"+chapter)
	pl := testutil.SeedPlayer(t, st, "ann-"+chapter, "sre", flock.ID)
	base := testutil.SeedRun(t, st, flock.ID, "coop", "debrief", pl)
	slug := "arc"
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flock.ID, ModuleSlug: "m", ModuleTitle: "M", Frame: "coop", Phase: "debrief",
		StartedAt: base.StartedAt, Settings: "{}", Chaos: "{}", DirectorState: `{"defeated":true}`,
		CampaignSlug: &slug, ChapterID: &chapter, NarratorMood: "calm", Modifiers: "[]", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{RunID: run.ID, PlayerID: pl.ID, Role: "sre"}); err != nil {
		t.Fatal(err)
	}
	for _, o := range []struct{ id, state string }{{"won-" + chapter, "verified"}, {"lost-" + chapter, "pending"}} {
		if _, err := st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
			ID: o.id, RunID: run.ID, Title: o.id, Verb: "fix", Verification: "monitoring", State: o.state,
			Weight: 1, Scope: "flock", AssignedRoleIds: "[]", Concepts: "[]", CheckSpec: "{}",
		}); err != nil {
			t.Fatal(err)
		}
	}
	target := "ns/Deployment/web"
	if _, err := st.Q.CreateChaosAlert(ctx, storegen.CreateChaosAlertParams{
		ID: ids.New(), RunID: run.ID, IncidentID: "crashloop", Layer: "workload", Severity: "high",
		Title: "Crashing pods", TargetRef: &target, Status: "active", FiredAt: base.StartedAt,
	}); err != nil {
		t.Fatal(err)
	}
	return run, pl
}

func TestRecordChapterResultBuildsTheArc(t *testing.T) {
	svc, st, ctx := newSvc(t)
	run, pl := finishedDay(t, st, ctx, "ch1")
	if err := scoring.New(st, testutil.NewBus(st)).SetRaw(ctx, run.ID, pl.ID, api.ScoringDimensionCorrectness, 80); err != nil {
		t.Fatal(err)
	}
	state, ok, err := svc.RecordChapterResult(ctx, run.ID)
	if err != nil || !ok {
		t.Fatalf("record: ok=%v err=%v", ok, err)
	}
	if state.CurrentChapterId != "ch2" {
		t.Errorf("the arc should move to day 2, got %q", state.CurrentChapterId)
	}
	if state.CompletedChapterIds == nil || len(*state.CompletedChapterIds) != 1 || (*state.CompletedChapterIds)[0] != "ch1" {
		t.Errorf("completed = %v", state.CompletedChapterIds)
	}
	ids := map[string]bool{}
	for _, sc := range state.Scars {
		ids[sc.Id] = true
		if sc.OriginRunId == nil || *sc.OriginRunId != run.ID || sc.StagingHints == nil {
			t.Errorf("scar lacks origin/staging hints: %+v", sc)
		}
	}
	if !ids["scar-ch1-lost-ch1"] || !ids["scar-ch1-crashloop"] || ids["scar-ch1-won-ch1"] {
		t.Errorf("scars should be exactly what was left broken, got %v", ids)
	}
	if len(state.Standings.Entries) != 1 || state.Standings.Entries[0].Rank != 1 || state.Standings.Entries[0].Total <= 0 {
		t.Errorf("standings = %+v", state.Standings.Entries)
	}
	if got := state.PlotThreads; len(got) != 1 || got[0] != "ch1:goose-defeated" {
		t.Errorf("plot threads = %v", got)
	}
	// Idempotent per run.
	if _, again, _ := svc.RecordChapterResult(ctx, run.ID); again {
		t.Error("a run is recorded once")
	}
}

func TestStandingsAccumulateAcrossDays(t *testing.T) {
	svc, st, ctx := newSvc(t)
	d1, p1 := finishedDay(t, st, ctx, "ch1")
	_ = scoring.New(st, testutil.NewBus(st)).SetRaw(ctx, d1.ID, p1.ID, api.ScoringDimensionCorrectness, 40)
	if _, _, err := svc.RecordChapterResult(ctx, d1.ID); err != nil {
		t.Fatal(err)
	}
	d2, p2 := finishedDay(t, st, ctx, "ch2")
	_ = scoring.New(st, testutil.NewBus(st)).SetRaw(ctx, d2.ID, p2.ID, api.ScoringDimensionCorrectness, 90)
	state, _, err := svc.RecordChapterResult(ctx, d2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state.CurrentChapterId != "ch2" {
		t.Errorf("the last day keeps the arc on its final chapter, got %q", state.CurrentChapterId)
	}
	if got := len(state.Standings.Entries); got != 2 {
		t.Fatalf("two different players should have two entries, got %d", got)
	}
	// Reconcile picks up finished days without being asked.
	if err := svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestRecordChapterResultIgnoresNonCampaignRuns(t *testing.T) {
	svc, st, ctx := newSvc(t)
	flock := testutil.SeedFlock(t, st, "f")
	run := testutil.SeedRun(t, st, flock.ID, "coop", "debrief")
	if _, ok, err := svc.RecordChapterResult(ctx, run.ID); ok || err != nil {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if _, _, err := svc.RecordChapterResult(ctx, "missing"); err == nil {
		t.Fatal("unknown run should 404")
	}
}
