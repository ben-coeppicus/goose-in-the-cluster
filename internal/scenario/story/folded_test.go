package story

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func addObjective(t *testing.T, d *Director, runID, id, state string, folded bool) {
	t.Helper()
	ctx := context.Background()
	if _, err := d.st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
		ID: id + "~" + runID, RunID: runID, Title: id, Verb: "fix", Verification: "monitoring", State: "pending",
		Scope: "flock", Weight: 1, Concepts: "[]", CheckSpec: "{}", AssignedRoleIds: "[]",
	}); err != nil {
		t.Fatal(err)
	}
	if err := d.st.Q.SetObjectiveRef(ctx, storegen.SetObjectiveRefParams{Ref: id, ID: id + "~" + runID}); err != nil {
		t.Fatal(err)
	}
	if state == "verified" {
		ev := "monitored"
		if folded {
			ev = FoldedEvidence
		}
		now := nowStr()
		if err := d.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
			State: "verified", Progress: 100, VerifiedAt: &now, Evidence: jsonx.ToString([]string{ev}), ID: id + "~" + runID,
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func revealedCount(t *testing.T, d *Director, runID string) int {
	t.Helper()
	beats, _ := d.st.Q.ListBeatsByRun(context.Background(), runID)
	n := 0
	for _, b := range beats {
		if b.RevealedAt != nil {
			n++
		}
	}
	return n
}

// A beat waiting on a folded (born-verified) objective must not fire at the
// start; it waits for its natural position in the run (FR-25).
func TestBeatOnFoldedObjectiveWaitsForItsNaturalPosition(t *testing.T) {
	m := module.Module{Slug: "m", Beats: []module.Beat{
		{ID: "open", Title: "open", Trigger: module.Trigger{On: "phase", Phase: "open"}},
		{ID: "late", Title: "late", Trigger: module.Trigger{On: "objective", ObjectiveID: "folded"}},
	}}
	d, st, run := fixture(t, m)
	ctx := context.Background()
	addObjective(t, d, run.ID, "folded", "verified", true)
	addObjective(t, d, run.ID, "live1", "pending", false)
	addObjective(t, d, run.ID, "live2", "pending", false)

	for i := 0; i < 3; i++ {
		if err := d.Tick(ctx, reload(t, st, run.ID), m); err != nil {
			t.Fatal(err)
		}
	}
	if got := revealedCount(t, d, run.ID); got != 1 {
		t.Fatalf("beat on a folded objective fired at the start: revealed=%d", got)
	}
	for _, id := range []string{"live1", "live2"} {
		now := nowStr()
		_ = st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{State: "verified", Progress: 100, VerifiedAt: &now, Evidence: "[]", ID: id + "~" + run.ID})
	}
	if err := d.Tick(ctx, reload(t, st, run.ID), m); err != nil {
		t.Fatal(err)
	}
	if got := revealedCount(t, d, run.ID); got != 2 {
		t.Fatalf("beat should fire once the live work reached its position: revealed=%d", got)
	}
}

func TestBeatOnRealVerifiedObjectiveStillFiresImmediately(t *testing.T) {
	m := module.Module{Slug: "m", Beats: []module.Beat{
		{ID: "b", Title: "b", Trigger: module.Trigger{On: "objective", ObjectiveID: "real"}},
	}}
	d, st, run := fixture(t, m)
	addObjective(t, d, run.ID, "real", "verified", false)
	if err := d.Tick(context.Background(), reload(t, st, run.ID), m); err != nil {
		t.Fatal(err)
	}
	if revealedCount(t, d, run.ID) != 1 {
		t.Fatal("a genuinely verified objective must trigger its beat")
	}
}
