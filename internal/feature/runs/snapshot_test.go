package runs

import (
	"context"
	"strings"
	"testing"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func snapshotModule() module.Module {
	trig := module.Trigger{On: "phase", Phase: "adventure"}
	return module.Module{
		Slug: "snap", Title: "Snap", LengthBand: "short", Frames: []string{"coop"}, Difficulty: "gentle",
		Hardening: "relaxed", ClusterPaths: []string{"byo"}, ScoringWeights: module.ScoringWeights{Correctness: 1},
		Beats: []module.Beat{
			{ID: "snap-b1", Title: "One", Kind: "scripted", Trigger: trig},
			{ID: "snap-b2", Title: "Two", Kind: "scripted", Trigger: trig},
			{ID: "snap-b3", Title: "Three", Kind: "scripted", Trigger: trig},
		},
		Objectives: []module.Objective{
			{ID: "fix-it", Title: "Fix it", Verb: "fix", Verification: "monitoring", Weight: 1,
				Check: module.Check{Kind: "deploymentReady", Params: map[string]string{"name": "web"}}},
			{ID: "sabotage", Title: "Secret", Verb: "fix", Verification: "monitoring", Weight: 1, Secret: true},
		},
	}
}

func TestResumeFromSnapshotRestoresBeatsObjectivesAndModifiers(t *testing.T) {
	s, st := populateSvc(t)
	ctx := context.Background()
	bus := testutil.NewBus(st)
	s.story = story.New(st, bus)
	s.chaos = chaos.New(fake.NewClientBuilder().Build(), st, bus, func(context.Context, string) (pkgchaos.Pack, error) { return pkgchaos.Pack{}, nil })
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced",
	}); err != nil {
		t.Fatal(err)
	}
	m := snapshotModule()
	if err := s.content.LoadBundle(ctx, content.OfficialSourceID, &pkgcontent.Bundle{Modules: []module.Module{m}}); err != nil {
		t.Fatal(err)
	}
	flock := testutil.SeedFlock(t, st, "f")
	player := testutil.SeedPlayer(t, st, "p", "sre", flock.ID)
	now := time.Now().UTC().Format(time.RFC3339)
	src, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flock.ID, ModuleSlug: m.Slug, ModuleTitle: m.Title, Frame: "coop", Phase: "adventure",
		StartedAt: now, Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: `{"chaosSeed":7}`, ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.story.InitBeats(ctx, src.ID, m); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"snap-b1", "snap-b2"} { // two beats seen, third pending
		_ = st.Q.RevealBeat(ctx, storegen.RevealBeatParams{RevealedAt: &now, ID: id})
	}
	_ = st.Q.SetRunCurrentBeat(ctx, storegen.SetRunCurrentBeatParams{CurrentBeatID: ptrTo("snap-b2"), NarratorMood: "calm", ID: src.ID})
	if err := s.createObjective(ctx, src.ID, draft{Objective: m.Objectives[0], Assignee: player.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.createObjective(ctx, src.ID, draft{Objective: m.Objectives[1], Assignee: player.ID}); err != nil {
		t.Fatal(err)
	}
	fixID := mustByRef(t, st, src.ID, "fix-it").ID
	_ = st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{State: "verified", Progress: 100, VerifiedAt: &now, Evidence: `["ready"]`, ID: fixID})

	snap, err := s.Snapshot(ctx, src.ID)
	if err != nil {
		t.Fatal(err)
	}
	resumed, err := s.ResumeFromSnapshot(ctx, api.RunResumeRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}

	// Beats already shown are not replayed; the pending one still is.
	beats, _ := st.Q.ListBeatsByRun(ctx, resumed.Id)
	if len(beats) != 3 {
		t.Fatalf("beats restaged: %d", len(beats))
	}
	for _, b := range beats {
		if seen := b.Ref != "snap-b3"; seen != (b.RevealedAt != nil) {
			t.Errorf("beat %s revealed=%v", b.Ref, b.RevealedAt != nil)
		}
		if !strings.Contains(b.ID, "~") {
			t.Errorf("beat %s should be run-scoped (the source run still owns the plain id)", b.ID)
		}
	}
	if resumed.CurrentBeatId == nil || authoredID(*resumed.CurrentBeatId) != "snap-b2" {
		t.Errorf("current beat = %v", resumed.CurrentBeatId)
	}

	// Objectives are run-scoped but keep their authored refs, state, flags and assignee.
	rows, _ := st.Q.ListObjectivesByRun(ctx, resumed.Id)
	if len(rows) != 2 {
		t.Fatalf("objectives = %d", len(rows))
	}
	for _, o := range rows {
		if !strings.Contains(o.ID, "~") || strings.Contains(o.Ref, "~") || o.RunID != resumed.Id {
			t.Errorf("objective not run-scoped: id=%s ref=%s", o.ID, o.Ref)
		}
		if o.AssigneePlayerID == nil || *o.AssigneePlayerID != player.ID {
			t.Errorf("assignee lost on %s", o.Ref)
		}
	}
	fix := mustByRef(t, st, resumed.Id, "fix-it")
	if fix.State != "verified" || fix.Progress != 100 || !strings.Contains(fix.CheckSpec, "deploymentReady") {
		t.Errorf("state/check not restored: %+v", fix)
	}
	if sec := mustByRef(t, st, resumed.Id, "sabotage"); sec.Secret != 1 {
		t.Error("secret flag lost")
	}

	// Run modifiers survive inside the snapshot payload.
	row, _ := st.Q.GetRun(ctx, resumed.Id)
	var mods api.ReplayModifiers
	if err := jsonx.Unmarshal(row.Modifiers, &mods); err != nil || mods.ChaosSeed == nil || *mods.ChaosSeed != 7 {
		t.Errorf("modifiers = %s", row.Modifiers)
	}
}

func mustByRef(t *testing.T, st *store.Store, runID, ref string) storegen.Objective {
	t.Helper()
	o, err := st.Q.GetObjectiveByRef(context.Background(), storegen.GetObjectiveByRefParams{RunID: runID, Ref: ref, ID: ref})
	if err != nil {
		t.Fatalf("objective %s in %s: %v", ref, runID, err)
	}
	return o
}

func ptrTo(s string) *string { return &s }
