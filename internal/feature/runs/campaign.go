package runs

import (
	"context"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

// chapterStart is what a campaign chapter contributes to starting a run.
type chapterStart struct {
	Chapter     pkgcontent.Chapter
	State       api.CampaignState
	Performance float64 // previous chapter's score, 0–1
	HasPerf     bool
}

// resolveChapter validates a campaign run request (FR-107): the chapter must
// belong to the campaign and play the requested module, and earlier days must
// be completed (or the host has moved the arc to this chapter). It returns the
// chapter, the arc's memory and how the flock did last time, for adaptive
// difficulty. Requests without a campaign return nil.
func (s *Service) resolveChapter(ctx context.Context, req api.RunStartRequest) (*chapterStart, error) {
	if req.CampaignSlug == nil {
		return nil, nil
	}
	camp, err := s.content.InternalCampaign(ctx, *req.CampaignSlug)
	if err != nil {
		return nil, err
	}
	if req.ChapterId == nil {
		return nil, apperr.BadRequest(apperr.CodeValidation, "a campaign run needs a chapterId")
	}
	idx := -1
	for i, ch := range camp.ChapterList {
		if ch.ID == *req.ChapterId {
			idx = i
		}
	}
	if idx < 0 {
		return nil, apperr.BadRequest(apperr.CodeValidation, "no such chapter in campaign: "+*req.ChapterId)
	}
	chapter := camp.ChapterList[idx]
	if chapter.ModuleSlug != req.ModuleSlug {
		return nil, apperr.BadRequest(apperr.CodeValidation, "chapter "+chapter.ID+" plays module "+chapter.ModuleSlug)
	}
	cs := api.CampaignState{CampaignSlug: camp.Slug}
	if row, gerr := s.st.Q.GetCampaignState(ctx, camp.Slug); gerr == nil {
		cs = projectCampaignState(row)
	}
	if idx > 0 && cs.CurrentChapterId != chapter.ID && !completedAll(camp.ChapterList[:idx], cs) {
		return nil, apperr.Conflict(apperr.CodeConflict, "chapter "+chapter.ID+" is locked until the earlier days are complete")
	}
	perf, ok := lastChapterPerformance(cs.Standings)
	return &chapterStart{Chapter: chapter, State: cs, Performance: perf, HasPerf: ok}, nil
}

func completedAll(chapters []pkgcontent.Chapter, cs api.CampaignState) bool {
	done := map[string]bool{}
	if cs.CompletedChapterIds != nil {
		for _, id := range *cs.CompletedChapterIds {
			done[id] = true
		}
	}
	for _, ch := range chapters {
		if !done[ch.ID] {
			return false
		}
	}
	return true
}

// restageScars brings the arc's narrative scars into the new day (FR-38/107):
// each scar is recapped by Honkbert, and a scar whose authored staging hints
// carry "incident:<id>" re-fires that incident, so yesterday's unresolved
// trouble is waiting in the fresh cluster. Scars are story consequences, never
// live cluster state carried over.
func (s *Service) restageScars(ctx context.Context, runID string, scars []api.Scar) {
	for _, sc := range scars {
		_, _ = s.story.Narrate(ctx, runID, "honkbert", "A scar from before: "+sc.Title+". "+sc.Description, "dry")
		if sc.StagingHints == nil {
			continue
		}
		for _, hint := range *sc.StagingHints {
			if id, ok := strings.CutPrefix(hint, "incident:"); ok && id != "" {
				_ = s.chaos.FireManual(ctx, runID, id, "")
			}
		}
	}
}

// scarIDs lists scar ids for the staging preview.
func scarIDs(scars []api.Scar) *[]api.Slug {
	if len(scars) == 0 {
		return nil
	}
	out := make([]api.Slug, 0, len(scars))
	for _, sc := range scars {
		out = append(out, sc.Id)
	}
	return &out
}
