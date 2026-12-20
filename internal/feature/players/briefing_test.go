package players

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	scenarioStory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// TestBriefingShowsOnlyReleasedWhispers covers FR-69: a role's briefing is
// private to that role and its whispers appear only as the guide releases them.
func TestBriefingShowsOnlyReleasedWhispers(t *testing.T) {
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	m := module.Module{Slug: "bm", Title: "B", Briefings: []module.Briefing{
		{RoleID: "observability", Title: "Obs", Body: "obs body", Whispers: []string{"w1", "w2"}},
		{RoleID: "security", Title: "Sec", Body: "sec body", Whispers: []string{"s1"}},
	}}
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{ID: "t", RepoUrl: "https://example.test/r", Kind: "community", State: "synced"}); err != nil {
		t.Fatal(err)
	}
	if err := st.Q.UpsertModule(ctx, storegen.UpsertModuleParams{Slug: "bm", SourceID: "t", Title: "B", CompanySlug: "co", LengthBand: "short", Doc: jsonx.ToString(m), UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	flock := ids.New()
	if _, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{ID: flock, Name: "f", HomeNamespaces: "[]", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	cursor := scenarioStory.Cursor{Whispers: map[string][]scenarioStory.Whisper{
		"observability": {{ID: "x1", Text: "w1 (cryptic)", Tone: "cryptic", At: time.Now()}},
	}}
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flock, ModuleSlug: "bm", ModuleTitle: "B", Frame: "coop", Phase: "adventure",
		StartedAt: now, Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm", Modifiers: "{}",
		ChaosPacks: "[]", StoryCursor: jsonx.ToString(cursor),
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = run
	mk := func(name, role string) string {
		pl, err := st.Q.CreatePlayer(ctx, storegen.CreatePlayerParams{ID: ids.New(), DisplayName: name, Role: role, FlockID: &flock, Language: "en", JoinedAt: now, LastSeenAt: now})
		if err != nil {
			t.Fatal(err)
		}
		return pl.ID
	}
	svc := New(st, testutil.NewBus(st), content.New(st))
	obs, err := svc.Briefing(ctx, mk("Ada", "observability"))
	if err != nil || obs.Body != "obs body" {
		t.Fatalf("observability briefing: %v %+v", err, obs)
	}
	if obs.Whispers == nil || len(*obs.Whispers) != 1 || (*obs.Whispers)[0].Text != "w1 (cryptic)" || (*obs.Whispers)[0].Id != "x1" {
		t.Fatalf("only the released whisper should show, stable id: %+v", obs.Whispers)
	}
	sec, err := svc.Briefing(ctx, mk("Bo", "security"))
	if err != nil || sec.Body != "sec body" || sec.Whispers != nil {
		t.Fatalf("security role must see its own briefing and no unreleased whispers: %v %+v", err, sec)
	}
}
