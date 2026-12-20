package campaigns

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/trail"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

// maxScarsPerChapter keeps the arc's memory legible: the heaviest few
// consequences of a day carry into the next.
const maxScarsPerChapter = 5

func recordedKey(runID string) string { return "campaign:recorded:" + runID }

// RecordChapterResult folds a finished campaign day into the arc's memory
// (FR-38/107): the chapter is completed and the arc moves to the next day, the
// flock's scores join the standings that decide the ending, unresolved
// trouble becomes narrative scars restaged into the next day's fresh cluster,
// and the day's outcome becomes plot threads. It is idempotent per run; ok is
// false when the run is not part of a campaign or was already recorded.
func (s *Service) RecordChapterResult(ctx context.Context, runID string) (state api.CampaignState, ok bool, err error) {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return state, false, apperr.NotFound("run-not-found", "no such run")
	}
	if row.CampaignSlug == nil || row.ChapterID == nil {
		return state, false, nil
	}
	camp, err := s.content.InternalCampaign(ctx, *row.CampaignSlug)
	if err != nil {
		return state, false, err
	}
	if _, gerr := s.st.Q.GetKV(ctx, recordedKey(runID)); gerr == nil {
		return state, false, nil
	}
	prev, err := s.State(ctx, camp.Slug)
	if err != nil {
		return state, false, err
	}
	run, err := s.runs.Get(ctx, runID, httpx.Principal{Kind: api.PrincipalHost})
	if err != nil {
		return state, false, err
	}
	next := prev
	next.Standings = mergeStandings(prev.Standings, *row.ChapterID, run.Scoreboard, s.playerFlocks(ctx))
	next.Scars = mergeScars(prev.Scars, s.chapterScars(ctx, row))
	next.PlotThreads = mergeThreads(prev.PlotThreads, s.chapterThreads(ctx, row))
	next.CompletedChapterIds, next.CurrentChapterId = completeChapter(camp, prev, *row.ChapterID)
	saved, err := s.save(ctx, next)
	if err != nil {
		return state, false, err
	}
	_ = s.st.Q.SetKV(ctx, storegen.SetKVParams{Key: recordedKey(runID), Value: "1", UpdatedAt: time.Now().UTC().Format(time.RFC3339)})
	if saved.CurrentChapterId != prev.CurrentChapterId {
		_, _ = s.bus.Publish(ctx, events.Input{
			Type: "campaign.chapter", Actor: "system",
			Payload: api.CampaignChapterPayload{
				CampaignSlug: camp.Slug, ChapterId: saved.CurrentChapterId,
				Type: api.CampaignChapterPayloadTypeCampaignChapter,
			},
		})
	}
	return saved, true, nil
}

// save persists the arc's memory.
func (s *Service) save(ctx context.Context, cs api.CampaignState) (api.CampaignState, error) {
	completed := []api.Slug{}
	if cs.CompletedChapterIds != nil {
		completed = *cs.CompletedChapterIds
	}
	cs.Standings.UpdatedAt = time.Now().UTC()
	row, err := s.st.Q.UpsertCampaignState(ctx, storegen.UpsertCampaignStateParams{
		CampaignSlug: cs.CampaignSlug, CurrentChapterID: cs.CurrentChapterId,
		CompletedChapterIds: jsonx.ToString(completed), Scars: jsonx.ToString(cs.Scars),
		Standings: jsonx.ToString(cs.Standings), PlotThreads: jsonx.ToString(cs.PlotThreads),
		Cliffhanger: cs.Cliffhanger, UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return cs, apperr.Wrap(err)
	}
	return projectCampaignState(row), nil
}

// completeChapter marks the chapter done and returns the next day to play.
func completeChapter(camp pkgcontent.Campaign, prev api.CampaignState, chapterID string) (*[]api.Slug, string) {
	completed := []api.Slug{}
	if prev.CompletedChapterIds != nil {
		completed = append(completed, *prev.CompletedChapterIds...)
	}
	if !containsSlug(completed, chapterID) {
		completed = append(completed, chapterID)
	}
	current := prev.CurrentChapterId
	for i, ch := range camp.ChapterList {
		if ch.ID == chapterID && i+1 < len(camp.ChapterList) && current == chapterID {
			current = camp.ChapterList[i+1].ID
		}
	}
	return &completed, current
}

// playerFlocks maps player id to flock id for standings attribution.
func (s *Service) playerFlocks(ctx context.Context) map[string]string {
	out := map[string]string{}
	if players, err := s.st.Q.ListPlayers(ctx); err == nil {
		for _, p := range players {
			if p.FlockID != nil {
				out[p.ID] = *p.FlockID
			}
		}
	}
	return out
}

// chapterScars derives the day's narrative scars from what was left broken:
// objectives never verified, and goose incidents the flock never contained.
func (s *Service) chapterScars(ctx context.Context, run storegen.Run) []api.Scar {
	chapter := *run.ChapterID
	var scars []api.Scar
	objectives, _ := s.st.Q.ListObjectivesByRun(ctx, run.ID)
	for _, o := range objectives {
		if o.Secret != 0 || o.State == string(api.ObjectiveStateVerified) {
			continue
		}
		ref := o.Ref
		if ref == "" {
			ref = o.ID
		}
		scars = append(scars, api.Scar{
			Id: "scar-" + chapter + "-" + ref, Title: "Unfinished: " + o.Title,
			Description:  "The flock left this unresolved: " + o.Title + ".",
			OriginRunId:  &run.ID,
			StagingHints: &[]string{"objective:" + ref},
		})
	}
	alerts, _ := s.st.Q.ListChaosAlerts(ctx, run.ID)
	for _, a := range alerts {
		if a.Status != "active" {
			continue
		}
		scars = append(scars, api.Scar{
			Id: "scar-" + chapter + "-" + a.IncidentID, Title: "Lingering: " + a.Title,
			Description:  "The goose's mischief was never contained: " + a.Title + ".",
			OriginRunId:  &run.ID,
			StagingHints: &[]string{"incident:" + a.IncidentID},
		})
	}
	if len(scars) > maxScarsPerChapter {
		scars = scars[:maxScarsPerChapter]
	}
	return scars
}

// chapterThreads are the plot threads the day leaves for the story to pick up.
func (s *Service) chapterThreads(ctx context.Context, run storegen.Run) []string {
	chapter := *run.ChapterID
	var threads []string
	var ds chaos.DirectorState
	if jsonx.Unmarshal(run.DirectorState, &ds) == nil && ds.Defeated {
		threads = append(threads, chapter+":goose-defeated")
	}
	if kv, err := s.st.Q.GetKV(ctx, "endgame:"+run.ID); err == nil {
		var out struct{ Winner string }
		if jsonx.Unmarshal(kv.Value, &out) == nil && out.Winner != "" {
			threads = append(threads, chapter+":saboteur-"+out.Winner+"-won")
		}
	}
	if _, err := s.st.Q.GetKV(ctx, trail.SaboteurKey(run.ID)); err == nil {
		threads = append(threads, chapter+":saboteur-among-us")
	}
	return threads
}

func mergeScars(have, add []api.Scar) []api.Scar {
	seen := map[string]bool{}
	for _, s := range have {
		seen[s.Id] = true
	}
	out := append([]api.Scar{}, have...)
	for _, s := range add {
		if !seen[s.Id] {
			out = append(out, s)
		}
	}
	return out
}

func mergeThreads(have, add []string) []string {
	seen := map[string]bool{}
	out := append([]string{}, have...)
	for _, t := range have {
		seen[t] = true
	}
	for _, t := range add {
		if !seen[t] {
			out = append(out, t)
		}
	}
	return out
}
