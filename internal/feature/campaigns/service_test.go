package campaigns

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/runs"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func newSvc(t *testing.T) (*Service, *store.Store, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	bus := testutil.NewBus(st)
	cs := content.New(st)
	ctx := context.Background()
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced",
	}); err != nil {
		t.Fatalf("create source: %v", err)
	}
	b := &pkgcontent.Bundle{
		Modules: []module.Module{{
			Slug: "m", Title: "M", LengthBand: "short",
			Frames: []string{"coop"}, Difficulty: "gentle", Hardening: "relaxed",
			ClusterPaths: []string{"byo"}, ScoringWeights: module.ScoringWeights{Correctness: 1},
			Beats:      []module.Beat{{ID: "b", Title: "B", Kind: "scripted", Trigger: module.Trigger{On: "phase", Phase: "brief"}}},
			Objectives: []module.Objective{{ID: "o", Title: "O", Verb: "fix", Verification: "monitoring", Weight: 1}},
		}},
		Campaigns: []pkgcontent.Campaign{{
			Slug: "arc", Title: "The Arc", Description: "A connected arc.",
			ChapterList: []pkgcontent.Chapter{
				{ID: "ch1", ModuleSlug: "m", Title: "Chapter 1"},
				{ID: "ch2", ModuleSlug: "m", Title: "Chapter 2"},
			},
		}},
	}
	if err := cs.LoadBundle(ctx, content.OfficialSourceID, b); err != nil {
		t.Fatalf("load bundle: %v", err)
	}
	rs := runs.New(st, bus, cs, scoring.New(st, bus), nil, nil, nil, nil, nil)
	return New(st, bus, cs, rs), st, ctx
}

func TestListAndGet(t *testing.T) {
	svc, _, ctx := newSvc(t)
	list, err := svc.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %+v", err, list)
	}
	if list[0].Slug != "arc" || list[0].Chapters != 2 {
		t.Fatalf("summary: %+v", list[0])
	}
	c, err := svc.Get(ctx, "arc")
	if err != nil || len(c.ChapterList) != 2 {
		t.Fatalf("get: %v %+v", err, c)
	}
	if _, err := svc.Get(ctx, "nope"); err == nil {
		t.Fatal("expected not-found for unknown campaign")
	}
}

func TestStateDefault(t *testing.T) {
	svc, _, ctx := newSvc(t)
	st, err := svc.State(ctx, "arc")
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	if st.CurrentChapterId != "ch1" {
		t.Fatalf("default current chapter: %q", st.CurrentChapterId)
	}
	if st.CompletedChapterIds != nil || len(st.Scars) != 0 {
		t.Fatalf("expected fresh state: %+v", st)
	}
	if _, err := svc.State(ctx, "nope"); err == nil {
		t.Fatal("expected not-found for unknown campaign")
	}
}

func TestAdvanceAndExport(t *testing.T) {
	svc, st, ctx := newSvc(t)
	cliff := "The goose vanished into the night..."
	updated, err := svc.Advance(ctx, "arc", api.CampaignAdvanceRequest{ChapterId: "ch2", Cliffhanger: &cliff})
	if err != nil {
		t.Fatalf("advance: %v", err)
	}
	if updated.CurrentChapterId != "ch2" {
		t.Fatalf("current chapter: %q", updated.CurrentChapterId)
	}
	if updated.CompletedChapterIds == nil || len(*updated.CompletedChapterIds) != 1 || (*updated.CompletedChapterIds)[0] != "ch1" {
		t.Fatalf("completed chapters: %+v", updated.CompletedChapterIds)
	}
	if updated.Cliffhanger == nil || *updated.Cliffhanger != cliff {
		t.Fatalf("cliffhanger: %+v", updated.Cliffhanger)
	}

	// Persisted: a fresh read agrees.
	again, err := svc.State(ctx, "arc")
	if err != nil || again.CurrentChapterId != "ch2" {
		t.Fatalf("state after advance: %v %+v", err, again)
	}

	// Advancing to the same chapter does not duplicate the completed list.
	same, err := svc.Advance(ctx, "arc", api.CampaignAdvanceRequest{ChapterId: "ch2"})
	if err != nil {
		t.Fatalf("advance same: %v", err)
	}
	if same.CompletedChapterIds == nil || len(*same.CompletedChapterIds) != 1 {
		t.Fatalf("completed duplicated: %+v", same.CompletedChapterIds)
	}

	// Unknown chapter is rejected.
	if _, err := svc.Advance(ctx, "arc", api.CampaignAdvanceRequest{ChapterId: "bogus"}); err == nil {
		t.Fatal("expected rejection of unknown chapter")
	}

	// The transition emitted a campaign.chapter event.
	evs, err := st.Q.ListEventsByType(ctx, storegen.ListEventsByTypeParams{Type: "campaign.chapter", Limit: 10})
	if err != nil || len(evs) == 0 {
		t.Fatalf("campaign.chapter events: %v %d", err, len(evs))
	}

	// Export carries the state and a timestamp.
	exp, err := svc.ExportState(ctx, "arc")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if exp.State.CurrentChapterId != "ch2" || exp.ExportedAt.IsZero() {
		t.Fatalf("export: %+v", exp)
	}
}

func TestStandings(t *testing.T) {
	svc, st, ctx := newSvc(t)
	// No state yet: empty standings.
	empty, err := svc.Standings(ctx, "arc")
	if err != nil || len(empty.Entries) != 0 {
		t.Fatalf("empty standings: %v %+v", err, empty)
	}
	// Seed stored standings and read them back.
	standings := api.Standings{UpdatedAt: time.Now().UTC()}
	standings.Entries = append(standings.Entries, struct {
		ChapterScores *[]struct {
			ChapterId api.Slug `json:"chapterId"`
			Score     float32  `json:"score"`
		} `json:"chapterScores,omitempty"`
		DisplayName string    `json:"displayName"`
		FlockId     *api.ULID `json:"flockId,omitempty"`
		PlayerId    *api.ULID `json:"playerId,omitempty"`
		Rank        int       `json:"rank"`
		Total       float32   `json:"total"`
	}{DisplayName: "Ada", Rank: 1, Total: 42})
	if _, err := st.Q.UpsertCampaignState(ctx, storegen.UpsertCampaignStateParams{
		CampaignSlug: "arc", CurrentChapterID: "ch1", CompletedChapterIds: "[]",
		Scars: "[]", Standings: jsonx.ToString(standings), PlotThreads: "[]",
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("seed standings: %v", err)
	}
	got, err := svc.Standings(ctx, "arc")
	if err != nil || len(got.Entries) != 1 || got.Entries[0].Total != 42 {
		t.Fatalf("standings: %v %+v", err, got)
	}
}

func TestCompare(t *testing.T) {
	svc, st, ctx := newSvc(t)
	now := time.Now().UTC().Format(time.RFC3339)
	flock, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{ID: ids.New(), Name: "F", HomeNamespaces: "[]", CreatedAt: now})
	if err != nil {
		t.Fatalf("flock: %v", err)
	}
	player, err := st.Q.CreatePlayer(ctx, storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: "Ada", Role: "sre", FlockID: &flock.ID, Language: "en", JoinedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatalf("player: %v", err)
	}
	var runIDs []string
	for i := 0; i < 2; i++ {
		run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
			ID: ids.New(), FlockID: flock.ID, ModuleSlug: "m", ModuleTitle: "M",
			Frame: "coop", Phase: "adventure", StartedAt: now, Settings: "{}", Chaos: "{}",
			DirectorState: "{}", NarratorMood: "calm", Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
		})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if err := st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{RunID: run.ID, PlayerID: player.ID, Role: "sre"}); err != nil {
			t.Fatalf("run player: %v", err)
		}
		if err := st.Q.UpsertScore(ctx, storegen.UpsertScoreParams{
			RunID: run.ID, PlayerID: player.ID, Dimension: "correctness", Raw: 80, UpdatedAt: now,
		}); err != nil {
			t.Fatalf("score: %v", err)
		}
		runIDs = append(runIDs, run.ID)
	}
	cmp, err := svc.Compare(ctx, runIDs)
	if err != nil || len(cmp.Runs) != 2 {
		t.Fatalf("compare: %v %+v", err, cmp)
	}
}

func TestAdvanceNotFound(t *testing.T) {
	svc, _, ctx := newSvc(t)
	_, err := svc.Advance(ctx, "nope", api.CampaignAdvanceRequest{ChapterId: "ch1"})
	if err == nil {
		t.Fatal("expected not-found")
	}
	if e, ok := err.(*apperr.Error); !ok || e.Status != 404 {
		t.Fatalf("expected 404, got %v", err)
	}
}
