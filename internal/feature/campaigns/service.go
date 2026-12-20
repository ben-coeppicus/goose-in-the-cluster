// Package campaigns owns connected arcs (FR-37/38/107): the catalog, the arc's
// session memory (current chapter, scars, standings, plot threads, cliffhanger),
// host-driven chapter transitions and parallel-run comparison. Declarations are
// served by content; continuity lives in campaign_state and is exported for the
// local profile so epics survive session teardown (FR-84 pattern).
package campaigns

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/runs"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

// Service owns campaign continuity and comparison.
type Service struct {
	st      *store.Store
	bus     *events.Bus
	content *content.Service
	runs    *runs.Service
}

// New builds the campaigns service.
func New(st *store.Store, bus *events.Bus, contentSvc *content.Service, runsSvc *runs.Service) *Service {
	return &Service{st: st, bus: bus, content: contentSvc, runs: runsSvc}
}

// List returns the campaign catalog across content sources.
func (s *Service) List(ctx context.Context) ([]api.CampaignSummary, error) {
	return s.content.Campaigns(ctx)
}

// Get returns the full campaign declaration.
func (s *Service) Get(ctx context.Context, slug string) (api.Campaign, error) {
	return s.content.GetCampaign(ctx, slug)
}

// State returns the arc's memory in this session (FR-38). With no stored state
// yet, the arc starts fresh at its first chapter with empty scars/standings.
func (s *Service) State(ctx context.Context, slug string) (api.CampaignState, error) {
	c, err := s.content.InternalCampaign(ctx, slug)
	if err != nil {
		return api.CampaignState{}, err
	}
	row, err := s.st.Q.GetCampaignState(ctx, slug)
	if err == nil {
		return projectCampaignState(row), nil
	}
	return freshState(c), nil
}

// Advance moves the arc to its next chapter (host), completing the previous
// chapter and optionally saving a cliffhanger with the transition (FR-38).
func (s *Service) Advance(ctx context.Context, slug string, req api.CampaignAdvanceRequest) (api.CampaignState, error) {
	c, err := s.content.InternalCampaign(ctx, slug)
	if err != nil {
		return api.CampaignState{}, err
	}
	if !chapterInCampaign(c, req.ChapterId) {
		return api.CampaignState{}, apperr.BadRequest(apperr.CodeValidation, "no such chapter in campaign: "+req.ChapterId)
	}
	prev, err := s.State(ctx, slug)
	if err != nil {
		return api.CampaignState{}, err
	}
	completed := []api.Slug{}
	if prev.CompletedChapterIds != nil {
		completed = append(completed, *prev.CompletedChapterIds...)
	}
	if prev.CurrentChapterId != "" && prev.CurrentChapterId != req.ChapterId && !containsSlug(completed, prev.CurrentChapterId) {
		completed = append(completed, prev.CurrentChapterId)
	}
	cliff := prev.Cliffhanger
	if req.Cliffhanger != nil {
		cliff = req.Cliffhanger
	}
	row, err := s.st.Q.UpsertCampaignState(ctx, storegen.UpsertCampaignStateParams{
		CampaignSlug: slug, CurrentChapterID: req.ChapterId,
		CompletedChapterIds: jsonx.ToString(completed),
		Scars:               jsonx.ToString(prev.Scars),
		Standings:           jsonx.ToString(prev.Standings),
		PlotThreads:         jsonx.ToString(prev.PlotThreads),
		Cliffhanger:         cliff,
		UpdatedAt:           time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.CampaignState{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "campaign.chapter", Actor: "system",
		Payload: api.CampaignChapterPayload{
			CampaignSlug: slug, ChapterId: req.ChapterId,
			Type: api.CampaignChapterPayloadTypeCampaignChapter,
		},
	})
	return projectCampaignState(row), nil
}

// ExportState shapes campaign continuity for local persistence (FR-84 pattern).
func (s *Service) ExportState(ctx context.Context, slug string) (api.CampaignStateExport, error) {
	st, err := s.State(ctx, slug)
	if err != nil {
		return api.CampaignStateExport{}, err
	}
	return api.CampaignStateExport{State: st, ExportedAt: time.Now().UTC()}, nil
}

// Standings returns the campaign totals that decide the arc's ending. Stored
// standings are authoritative; with none saved yet the totals are empty.
func (s *Service) Standings(ctx context.Context, slug string) (api.Standings, error) {
	if _, err := s.content.InternalCampaign(ctx, slug); err != nil {
		return api.Standings{}, err
	}
	row, err := s.st.Q.GetCampaignState(ctx, slug)
	if err != nil {
		return api.Standings{UpdatedAt: time.Now().UTC()}, nil
	}
	var standings api.Standings
	_ = jsonx.Unmarshal(row.Standings, &standings)
	return standings, nil
}

// Compare builds side-by-side parallel-run scoreboards.
func (s *Service) Compare(ctx context.Context, runIDs []string) (api.RunCompare, error) {
	return s.runs.Compare(ctx, runIDs)
}

// freshState is the arc's memory before any run has touched it.
func freshState(c pkgcontent.Campaign) api.CampaignState {
	cs := api.CampaignState{
		CampaignSlug: c.Slug,
		PlotThreads:  []string{},
		Scars:        []api.Scar{},
		Standings:    api.Standings{UpdatedAt: time.Now().UTC()},
	}
	if len(c.ChapterList) > 0 {
		cs.CurrentChapterId = c.ChapterList[0].ID
	}
	return cs
}

func chapterInCampaign(c pkgcontent.Campaign, chapterID string) bool {
	for _, ch := range c.ChapterList {
		if ch.ID == chapterID {
			return true
		}
	}
	return false
}

func containsSlug(in []api.Slug, s string) bool {
	for _, v := range in {
		if v == s {
			return true
		}
	}
	return false
}

// projectCampaignState renders the stored continuity row to the API projection.
// It mirrors runs.projectCampaignState so snapshots and live reads agree.
func projectCampaignState(st storegen.CampaignState) api.CampaignState {
	cs := api.CampaignState{
		CampaignSlug: st.CampaignSlug, CurrentChapterId: st.CurrentChapterID,
		PlotThreads: jsonx.Strings(st.PlotThreads),
	}
	if completed := jsonx.Strings(st.CompletedChapterIds); len(completed) > 0 {
		slugs := make([]api.Slug, 0, len(completed))
		slugs = append(slugs, completed...)
		cs.CompletedChapterIds = &slugs
	}
	var scars []api.Scar
	_ = jsonx.Unmarshal(st.Scars, &scars)
	cs.Scars = scars
	var standings api.Standings
	_ = jsonx.Unmarshal(st.Standings, &standings)
	cs.Standings = standings
	if st.Cliffhanger != nil {
		cs.Cliffhanger = st.Cliffhanger
	}
	return cs
}
