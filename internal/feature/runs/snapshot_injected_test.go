package runs

import (
	"context"
	"testing"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// injectedRun builds a run with two host-injected beats and returns its snapshot.
func injectedRun(t *testing.T) (*Service, api.RunSnapshot, string) {
	t.Helper()
	s, st := populateSvc(t)
	ctx := context.Background()
	bus := testutil.NewBus(st)
	s.story = story.New(st, bus)
	s.chaos = chaos.New(fake.NewClientBuilder().Build(), st, bus, func(context.Context, string) (pkgchaos.Pack, error) { return pkgchaos.Pack{}, nil })
	_, _ = st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced"})
	m := snapshotModule()
	if err := s.content.LoadBundle(ctx, content.OfficialSourceID, &pkgcontent.Bundle{Modules: []module.Module{m}}); err != nil {
		t.Fatal(err)
	}
	flock := testutil.SeedFlock(t, st, "f")
	now := time.Now().UTC().Format(time.RFC3339)
	src, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flock.ID, ModuleSlug: m.Slug, ModuleTitle: m.Title, Frame: "coop", Phase: "adventure",
		StartedAt: now, Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.story.InitBeats(ctx, src.ID, m); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"Plot twist", "Second wind"} {
		if err := s.story.InjectBeat(ctx, src.ID, api.ManualBeatRequest{Title: title, Body: title + " body"}); err != nil {
			t.Fatal(err)
		}
	}
	snap, err := s.Snapshot(ctx, src.ID)
	if err != nil {
		t.Fatal(err)
	}
	return s, snap, src.ID
}

func TestInjectedBeatsGetStableRefsAndSurviveResume(t *testing.T) {
	s, snap, srcID := injectedRun(t)
	ctx := context.Background()
	src, _ := s.st.Q.ListBeatsByRun(ctx, srcID)
	refs := map[string]bool{}
	for _, b := range src {
		refs[b.Ref] = true
	}
	if !refs["injected-1"] || !refs["injected-2"] {
		t.Fatalf("injected beats lack stable refs: %v", refs)
	}
	resumed, err := s.ResumeFromSnapshot(ctx, api.RunResumeRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := s.st.Q.ListBeatsByRun(ctx, resumed.Id)
	byRef := map[string]storegen.Beat{}
	for _, b := range got {
		byRef[b.Ref] = b
	}
	for ref, title := range map[string]string{"injected-1": "Plot twist", "injected-2": "Second wind"} {
		b, ok := byRef[ref]
		if !ok || b.Title != title || b.Body != title+" body" || b.RevealedAt == nil {
			t.Errorf("%s not restored: %+v", ref, b)
		}
	}
	if resumed.CurrentBeatId == nil || authoredID(*resumed.CurrentBeatId) != "injected-2" {
		t.Errorf("current beat = %v, want the injected beat", resumed.CurrentBeatId)
	}
	// A fresh injection continues the numbering instead of colliding.
	if err := s.story.InjectBeat(ctx, resumed.Id, api.ManualBeatRequest{Title: "Third", Body: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.st.Q.GetBeatByRef(ctx, storegen.GetBeatByRefParams{RunID: resumed.Id, Ref: "injected-3", ID: "injected-3"}); err != nil {
		t.Errorf("numbering did not continue: %v", err)
	}
}

// Snapshots without the injected-beat state (older ones) still resume.
func TestResumeOldSnapshotWithoutInjectedState(t *testing.T) {
	s, snap, _ := injectedRun(t)
	trail := []api.ReplayEntry{}
	for _, e := range *snap.Trail {
		if string(e.Type) != snapshotStateType {
			trail = append(trail, e)
		}
	}
	snap.Trail = &trail
	resumed, err := s.ResumeFromSnapshot(context.Background(), api.RunResumeRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := s.st.Q.ListBeatsByRun(context.Background(), resumed.Id)
	for _, b := range got {
		if story.IsInjectedRef(b.Ref) {
			t.Errorf("old snapshot cannot carry injected beat %s", b.Ref)
		}
	}
	if len(got) != 3 {
		t.Errorf("authored beats = %d", len(got))
	}
}
