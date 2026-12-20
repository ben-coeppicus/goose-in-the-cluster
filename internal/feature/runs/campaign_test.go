package runs

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func campaignSvc(t *testing.T) (*Service, context.Context) {
	t.Helper()
	s, st := populateSvc(t)
	ctx := context.Background()
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced",
	}); err != nil {
		t.Fatal(err)
	}
	mod := func(slug string) module.Module {
		return module.Module{
			Slug: slug, Title: slug, LengthBand: "short", Frames: []string{"coop"}, Difficulty: "gentle",
			Hardening: "relaxed", ClusterPaths: []string{"byo"}, ScoringWeights: module.ScoringWeights{Correctness: 1},
			Beats:      []module.Beat{{ID: "b", Title: "B", Kind: "scripted", Trigger: module.Trigger{On: "phase", Phase: "brief"}}},
			Objectives: []module.Objective{{ID: "o", Title: "O", Verb: "fix", Verification: "monitoring", Weight: 1}},
		}
	}
	b := &pkgcontent.Bundle{
		Modules: []module.Module{mod("m1"), mod("m2")},
		Campaigns: []pkgcontent.Campaign{{
			Slug: "arc", Title: "Arc", Description: "d",
			ChapterList: []pkgcontent.Chapter{
				{ID: "d1", ModuleSlug: "m1", Title: "Day 1", DayIndex: 1, Frame: "coop"},
				{ID: "d2", ModuleSlug: "m2", Title: "Day 2", DayIndex: 2, Frame: "race"},
			},
		}},
	}
	if err := s.content.LoadBundle(ctx, content.OfficialSourceID, b); err != nil {
		t.Fatal(err)
	}
	return s, ctx
}

func TestResolveChapter(t *testing.T) {
	s, ctx := campaignSvc(t)
	req := func(module, chapter string) api.RunStartRequest {
		return api.RunStartRequest{ModuleSlug: module, CampaignSlug: ptr.To("arc"), ChapterId: ptr.To(chapter)}
	}
	if c, err := s.resolveChapter(ctx, api.RunStartRequest{ModuleSlug: "m1"}); c != nil || err != nil {
		t.Fatalf("standalone runs have no chapter: %v %v", c, err)
	}
	if c, err := s.resolveChapter(ctx, req("m1", "d1")); err != nil || c.Chapter.DayIndex != 1 || c.HasPerf {
		t.Fatalf("day 1 opens the arc: %+v %v", c, err)
	}
	for name, r := range map[string]api.RunStartRequest{
		"unknown chapter": req("m1", "nope"),
		"wrong module":    req("m2", "d1"),
		"missing chapter": {ModuleSlug: "m1", CampaignSlug: ptr.To("arc")},
		"day 2 is locked": req("m2", "d2"),
	} {
		if _, err := s.resolveChapter(ctx, r); err == nil {
			t.Errorf("%s should be refused", name)
		}
	}
	// Once the host moves the arc to day 2 (or day 1 is completed) it opens.
	if _, err := s.st.Q.UpsertCampaignState(ctx, storegen.UpsertCampaignStateParams{
		CampaignSlug: "arc", CurrentChapterID: "d2", CompletedChapterIds: `["d1"]`, Scars: "[]",
		Standings:   `{"entries":[{"displayName":"a","rank":1,"total":80,"chapterScores":[{"chapterId":"d1","score":80}]}],"updatedAt":"2026-01-01T00:00:00Z"}`,
		PlotThreads: "[]", UpdatedAt: "2026-01-01T00:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}
	c, err := s.resolveChapter(ctx, req("m2", "d2"))
	if err != nil || !c.HasPerf || c.Performance != 0.8 || c.Chapter.Frame != "race" {
		t.Fatalf("day 2 with history: %+v %v", c, err)
	}
}

func TestRestageScarsNarratesEachScar(t *testing.T) {
	s, ctx := campaignSvc(t)
	s.story = storyForTest(s)
	flock := testutil.SeedFlock(t, s.st, "f")
	run := testutil.SeedRun(t, s.st, flock.ID, "coop", "brief")
	s.restageScars(ctx, run.ID, []api.Scar{{Id: "scar-1", Title: "Lingering: Crashing pods", Description: "never contained"}})
	lines, _ := s.st.Q.ListNarratorLines(ctx, storegen.ListNarratorLinesParams{RunID: run.ID, Limit: 10})
	if len(lines) != 1 {
		t.Fatalf("expected one recap line, got %d", len(lines))
	}
	if ids := scarIDs([]api.Scar{{Id: "scar-1"}}); ids == nil || (*ids)[0] != "scar-1" || scarIDs(nil) != nil {
		t.Errorf("scarIds = %v", ids)
	}
}

func storyForTest(s *Service) *story.Director { return story.New(s.st, s.bus) }
