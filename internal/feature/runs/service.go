package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/dbx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/session"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/staging"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/trail"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service orchestrates run lifecycle and host controls.
type Service struct {
	st      *store.Store
	bus     *events.Bus
	content *content.Service
	scoring *scoring.Service
	staging *staging.Service
	session *session.Service
	cluster *cluster.Service
	chaos   *chaos.Engine
	story   *story.Director
	trail   *trail.Trail
}

// New builds the runs service.
func New(st *store.Store, bus *events.Bus, contentSvc *content.Service, sc *scoring.Service,
	stg *staging.Service, sess *session.Service, cl *cluster.Service, ch *chaos.Engine, dir *story.Director) *Service {
	return &Service{st: st, bus: bus, content: contentSvc, scoring: sc, staging: stg,
		session: sess, cluster: cl, chaos: ch, story: dir,
		trail: trail.New(st, bus, sc, nil)}
}

// WithTrail shares the operator-wide action trail (cross-flock rules and the
// gathering's flags and mutual aid) with the run service's investigations.
func (s *Service) WithTrail(t *trail.Trail) *Service {
	s.trail = t
	return s
}

// Start starts a module run (host). Consent must be answered (FR-52); one
// active run per flock (gatherings/races).
func (s *Service) Start(ctx context.Context, req api.RunStartRequest, hostPlayerID string) (api.Run, error) {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.Run{}, apperr.Wrap(err)
	}
	if sess.MetricsConsent == string(api.MetricsChoiceUnset) {
		return api.Run{}, apperr.Conflict(apperr.CodeConsentRequired, "metrics consent must be answered before play (FR-52)")
	}
	m, err := s.content.InternalModule(ctx, req.ModuleSlug)
	if err != nil {
		return api.Run{}, err
	}

	flockID, err := s.resolveFlock(ctx, req.FlockId)
	if err != nil {
		return api.Run{}, err
	}
	if active, aerr := s.st.Q.GetActiveRunByFlock(ctx, flockID); aerr == nil && active.ID != "" {
		return api.Run{}, apperr.Conflict(apperr.CodeRunActive, "this flock already has an active run")
	}

	chapter, err := s.resolveChapter(ctx, req)
	if err != nil {
		return api.Run{}, err
	}
	frame := m.Frames[0]
	if chapter != nil && chapter.Chapter.Frame != "" {
		frame = chapter.Chapter.Frame // each capstone day plays its own frame
	}
	if req.Frame != nil {
		frame = string(*req.Frame)
	}
	hardening := m.Hardening
	if req.Hardening != nil {
		hardening = string(*req.Hardening)
	}
	solo := req.Solo != nil && *req.Solo
	if solo {
		m = soloModule(m) // fewer parallel tasks and incidents; same story, verbs, ending (FR-25)
	}
	knobs := m.DifficultyKnobs
	if chapter != nil && chapter.HasPerf {
		knobs = adaptKnobs(knobs, chapter.Performance) // adaptive difficulty across days
	}
	if req.Difficulty != nil {
		knobs = mergeKnobs(knobs, *req.Difficulty)
	}
	settings := api.RunSettings{
		Frame: api.Frame(frame), Hardening: api.HardeningLevel(hardening), Solo: solo,
		Difficulty: api.DifficultyKnobs{
			ConceptTier: ptr.To(knobs.ConceptTier), ChaosIntensity: ptr.To(knobs.ChaosIntensity),
			TimePressure: ptr.To(knobs.TimePressure), InformationScarcity: ptr.To(knobs.InformationScarcity),
			CoordinationComplexity: ptr.To(knobs.CoordinationComplexity),
		},
	}
	packs := m.Chaos.Packs
	if req.ChaosPacks != nil {
		packs = append(packs, *req.ChaosPacks...)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	var dayIndex *int64
	if chapter != nil && chapter.Chapter.DayIndex > 0 {
		dayIndex = ptr.To(int64(chapter.Chapter.DayIndex))
	}
	run, err := s.st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flockID, DayIndex: dayIndex, ModuleSlug: m.Slug, ModuleTitle: m.Title,
		Frame: frame, Phase: "staging", StartedAt: now, Solo: dbx.BoolInt[int64](solo),
		Settings: jsonx.ToString(settings), Chaos: "{}", DirectorState: "{}",
		CampaignSlug: req.CampaignSlug, ChapterID: req.ChapterId, NarratorMood: "calm",
		ScoringVariant: req.ScoringVariant, Skin: req.Skin,
		Modifiers: jsonx.ToString(req.Modifiers), ChaosPacks: jsonx.ToString(packs), StoryCursor: "{}",
	})
	if err != nil {
		return api.Run{}, apperr.Wrap(err)
	}

	if err := s.populate(ctx, run.ID, m, frame, flockID, hostPlayerID, solo); err != nil {
		return api.Run{}, err
	}
	if err := s.story.InitBeats(ctx, run.ID, m); err != nil {
		return api.Run{}, err
	}
	if err := s.chaos.Init(ctx, run.ID, m); err != nil {
		return api.Run{}, err
	}

	// Stage the module into the play area (preview → apply).
	var scars []api.Scar
	if chapter != nil {
		scars = chapter.State.Scars
	}
	if len(m.Staging.Namespaces) > 0 || len(m.Staging.Manifests) > 0 {
		preview, perr := s.staging.Preview(ctx, api.StagingPreviewRequest{ModuleSlug: m.Slug, ScarIds: scarIDs(scars)})
		if perr == nil {
			if _, aerr := s.staging.Apply(ctx, api.StagingApplyRequest{ModuleSlug: m.Slug, ConfirmationToken: preview.ConfirmationToken}); aerr != nil {
				return api.Run{}, aerr
			}
		}
	}

	s.restageScars(ctx, run.ID, scars)

	if err := s.setPhase(ctx, run.ID, api.RunPhaseBrief); err != nil {
		return api.Run{}, err
	}
	_ = s.st.Q.SetFlockActiveRun(ctx, storegen.SetFlockActiveRunParams{ActiveRunID: &run.ID, ID: flockID})
	_ = s.st.Q.SetSessionActiveRun(ctx, storegen.SetSessionActiveRunParams{ActiveRunID: &run.ID, ID: sess.ID})
	return s.Get(ctx, run.ID, httpx.Principal{Kind: api.PrincipalHost})
}

// Get returns the full run, filtering secrets per principal.
func (s *Service) Get(ctx context.Context, runID string, p httpx.Principal) (api.Run, error) {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.Run{}, apperr.NotFound("run-not-found", "no such run")
	}
	count := s.playerCount(ctx, runID)
	run := baseRun(row, count)

	objectives, err := s.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return api.Run{}, apperr.Wrap(err)
	}
	run.Objectives = []api.Objective{}
	for _, o := range objectives {
		if o.Secret != 0 && !s.canSeeSecret(p, o) {
			continue
		}
		run.Objectives = append(run.Objectives, objective(o))
	}

	weights := s.Weights(ctx, row)
	sb, err := s.scoring.Scoreboard(ctx, runID, weights)
	if err == nil {
		run.Scoreboard = sb
	}
	return run, nil
}

// List returns run history with optional filters.
func (s *Service) List(ctx context.Context, phase, flockID string) ([]api.RunSummary, error) {
	var rows []storegen.Run
	var err error
	switch {
	case flockID != "":
		rows, err = s.st.Q.ListRunsByFlock(ctx, flockID)
	case phase != "":
		rows, err = s.st.Q.ListRunsByPhase(ctx, phase)
	default:
		rows, err = s.st.Q.ListRuns(ctx)
	}
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.RunSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, summary(r, s.playerCount(ctx, r.ID)))
	}
	return out, nil
}
