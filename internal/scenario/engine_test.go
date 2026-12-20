package scenario

import (
	"context"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/runs"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/verifier"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func TestRankForPointsIsMonotonic(t *testing.T) {
	order := []string{"intern-goose", "gosling", "goose", "senior-goose", "staff-goose", "principal-goose", "chief-goose"}
	last := -1
	for _, pts := range []int{0, 10, 25, 45, 60, 75, 90, 100} {
		idx := -1
		for i, r := range order {
			if r == rankForPoints(pts) {
				idx = i
			}
		}
		if idx < last {
			t.Fatalf("rank regressed at %d points: %s", pts, rankForPoints(pts))
		}
		last = idx
	}
}

// A run that ends with gaps still ends: objectives are settled, only what the
// cluster proved earns badges, and the debrief opens (FR-34).
func TestFinalizeSettlesWithoutHardFail(t *testing.T) {
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	flock := ids.New()
	_, _ = st.Q.CreateFlock(ctx, storegen.CreateFlockParams{ID: flock, Name: "f", HomeNamespaces: "[]", CreatedAt: now})
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flock, ModuleSlug: "m", ModuleTitle: "M", Frame: "coop", Phase: "reckoning",
		StartedAt: now, Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	pl, _ := st.Q.CreatePlayer(ctx, storegen.CreatePlayerParams{ID: ids.New(), DisplayName: "A", Role: "sre", FlockID: &flock, Language: "en", JoinedAt: now, LastSeenAt: now})
	_ = st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{RunID: run.ID, PlayerID: pl.ID, Role: "sre"})
	for id, concepts := range map[string]string{"good": `["rbac"]`, "bad": `["secrets"]`} {
		_, err := st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
			ID: id, RunID: run.ID, Title: id, Verification: "monitoring", State: "pending", Weight: 1, Scope: "flock",
			AssignedRoleIds: "[]", Concepts: concepts,
			CheckSpec: `{"kind":"secretRotated","params":{"namespace":"ns","name":"` + map[string]string{"good": "ok", "bad": "leaky"}[id] + `"}}`,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	ok := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "ok", Namespace: "ns", Annotations: map[string]string{"goose.dev/rotated": "true"}}}
	leaky := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "leaky", Namespace: "ns", Annotations: map[string]string{"goose.dev/leaked": "true"}}}
	bus := events.NewBus(st)
	sc := scoring.New(st, bus)
	e := &Engine{st: st, bus: bus, scoring: sc, runs: runs.New(st, bus, content.New(st), sc, nil, nil, nil, nil, nil), verifier: verifier.New(fake.NewClientBuilder().WithObjects(ok, leaky).Build(), st, bus, sc)}
	aw := &fakeAwarder{}
	e.WithBadges(aw)

	e.finalize(ctx, run, module.Module{})

	if o, _ := st.Q.GetObjective(ctx, "good"); o.State != "verified" {
		t.Errorf("good: %s", o.State)
	}
	if o, _ := st.Q.GetObjective(ctx, "bad"); o.State != "missed" {
		t.Errorf("bad should be missed, not failed: %s", o.State)
	}
	// Badge selection (proven concepts only, catalog ids) is learning's job and
	// tested there; finalize must delegate once for this run.
	if len(aw.runs) != 1 || aw.runs[0] != run.ID {
		t.Errorf("finalize should award verified-play badges once: %v", aw.runs)
	}
	if got, _ := st.Q.GetRun(ctx, run.ID); got.DebriefAvailable != 1 {
		t.Error("debrief must open even when objectives slipped")
	}
}

// fakeAwarder records the runs finalize asked badges for.
type fakeAwarder struct{ runs []string }

func (f *fakeAwarder) AwardVerifiedPlayBadges(_ context.Context, runID string) (int, error) {
	f.runs = append(f.runs, runID)
	return 0, nil
}
