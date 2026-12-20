package runs

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func populateSvc(t *testing.T) (*Service, *store.Store) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	return &Service{st: st, bus: bus, content: content.New(st), scoring: scoring.New(st, bus)}, st
}

func sixTaskModule() module.Module {
	return module.Module{
		Slug: "m", RecommendedRoles: []string{"sre", "developer"},
		Beats: []module.Beat{{ID: "b", Trigger: module.Trigger{On: "objective", ObjectiveID: "t5"}}},
		Objectives: []module.Objective{
			planObj("t1", "investigate", 1), planObj("t2", "investigate", 1), planObj("t3", "fix", 2),
			planObj("t4", "fix", 1), planObj("t5", "build", 1), planObj("t6", "harden", 3),
		},
	}
}

func TestPopulateSoloFoldsTasksButKeepsTheStoryAlive(t *testing.T) {
	s, st := populateSvc(t)
	ctx := context.Background()
	flock := testutil.SeedFlock(t, st, "f")
	host := testutil.SeedPlayer(t, st, "solo", "sre", flock.ID)
	run := testutil.SeedRun(t, st, flock.ID, "coop", "adventure")
	if err := s.populate(ctx, run.ID, sixTaskModule(), "coop", flock.ID, host.ID, true); err != nil {
		t.Fatal(err)
	}
	rows, _ := st.Q.ListObjectivesByRun(ctx, run.ID)
	if len(rows) != 6 {
		t.Fatalf("every authored objective still exists, got %d", len(rows))
	}
	var folded, live int
	for _, o := range rows {
		if o.AssigneePlayerID == nil || *o.AssigneePlayerID != host.ID {
			t.Errorf("the lone goose holds %s", o.Title)
		}
		if o.State == "verified" {
			folded++
			if o.Weight != 0 || o.Concepts != "null" && o.Concepts != "[]" {
				t.Errorf("folded task must not score or award badges: %+v", o)
			}
			if o.Ref == "t5" {
				t.Error("the beat's objective must stay live")
			}
		} else {
			live++
		}
	}
	if live != 4 || folded != 2 { // ceil(6*0.6)=4
		t.Errorf("live=%d folded=%d", live, folded)
	}
	if got, _ := st.Q.GetObjectiveByRef(ctx, storegenRef(run.ID, "t5")); got.Ref != "t5" {
		t.Errorf("objectives resolve by authored ref: %+v", got)
	}
}

func TestPopulateScopesObjectiveIDsPerRun(t *testing.T) {
	s, st := populateSvc(t)
	ctx := context.Background()
	m := sixTaskModule()
	for _, name := range []string{"a", "b"} { // two flocks, same module, one cluster
		flock := testutil.SeedFlock(t, st, name)
		testutil.SeedPlayer(t, st, name, "sre", flock.ID)
		run := testutil.SeedRun(t, st, flock.ID, "coop", "adventure")
		if err := s.populate(ctx, run.ID, m, "coop", flock.ID, "", false); err != nil {
			t.Fatalf("flock %s: %v", name, err)
		}
		rows, _ := st.Q.ListObjectivesByRun(ctx, run.ID)
		if len(rows) != 6 {
			t.Fatalf("flock %s got %d objectives", name, len(rows))
		}
	}
}

func TestPopulateSeatsRecommendedRolesAndMatchesLevels(t *testing.T) {
	s, st := populateSvc(t)
	ctx := context.Background()
	flock := testutil.SeedFlock(t, st, "f")
	a := testutil.SeedPlayer(t, st, "newbie", "intern", flock.ID)
	b := testutil.SeedPlayer(t, st, "vet", "intern", flock.ID)
	_ = st.Q.AddCareerPoints(ctx, careerParams(b.ID, 120, "chief-goose"))
	run := testutil.SeedRun(t, st, flock.ID, "coop", "adventure")
	if err := s.populate(ctx, run.ID, sixTaskModule(), "coop", flock.ID, "", false); err != nil {
		t.Fatal(err)
	}
	rows, _ := st.Q.ListObjectivesByRun(ctx, run.ID)
	deep := map[string]string{}
	for _, o := range rows {
		if o.AssigneePlayerID == nil {
			t.Fatalf("every task should have a personal owner at a two-goose table: %s", o.Title)
		}
		deep[o.Ref] = *o.AssigneePlayerID
	}
	// Interns are given the module's roles at seating; either way
	// the work splits evenly rather than the veteran hoarding the deep work.
	counts := map[string]int{}
	for _, p := range deep {
		counts[p]++
	}
	if counts[a.ID] != 3 || counts[b.ID] != 3 {
		t.Errorf("work should split evenly, got %v", counts)
	}
}

func storegenRef(runID, ref string) storegen.GetObjectiveByRefParams {
	return storegen.GetObjectiveByRefParams{RunID: runID, Ref: ref, ID: ref}
}

func careerParams(id string, points int64, rank string) storegen.AddCareerPointsParams {
	return storegen.AddCareerPointsParams{CareerPoints: points, GooseRank: rank, ID: id}
}
