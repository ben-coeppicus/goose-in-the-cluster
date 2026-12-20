package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/session"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/staging"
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
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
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
}

// New builds the runs service.
func New(st *store.Store, bus *events.Bus, contentSvc *content.Service, sc *scoring.Service,
	stg *staging.Service, sess *session.Service, cl *cluster.Service, ch *chaos.Engine, dir *story.Director) *Service {
	return &Service{st: st, bus: bus, content: contentSvc, scoring: sc, staging: stg,
		session: sess, cluster: cl, chaos: ch, story: dir}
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

	frame := m.Frames[0]
	if req.Frame != nil {
		frame = string(*req.Frame)
	}
	hardening := m.Hardening
	if req.Hardening != nil {
		hardening = string(*req.Hardening)
	}
	solo := req.Solo != nil && *req.Solo
	knobs := m.DifficultyKnobs
	if req.Difficulty != nil {
		knobs = mergeKnobs(knobs, *req.Difficulty)
	}
	settings := api.RunSettings{
		Frame: api.Frame(frame), Hardening: api.HardeningLevel(hardening), Solo: solo,
		Difficulty: api.DifficultyKnobs{
			ConceptTier: intPtr(knobs.ConceptTier), ChaosIntensity: intPtr(knobs.ChaosIntensity),
			TimePressure: intPtr(knobs.TimePressure), InformationScarcity: intPtr(knobs.InformationScarcity),
			CoordinationComplexity: intPtr(knobs.CoordinationComplexity),
		},
	}
	packs := m.Chaos.Packs
	if req.ChaosPacks != nil {
		packs = append(packs, *req.ChaosPacks...)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	run, err := s.st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flockID, ModuleSlug: m.Slug, ModuleTitle: m.Title,
		Frame: frame, Phase: "staging", StartedAt: now, Solo: boolInt(solo),
		Settings: jsonx.ToString(settings), Chaos: "{}", DirectorState: "{}",
		CampaignSlug: req.CampaignSlug, ChapterID: req.ChapterId, NarratorMood: "calm",
		ScoringVariant: req.ScoringVariant, Skin: req.Skin,
		Modifiers: jsonx.ToString(req.Modifiers), ChaosPacks: jsonx.ToString(packs), StoryCursor: "{}",
	})
	if err != nil {
		return api.Run{}, apperr.Wrap(err)
	}

	if err := s.initObjectives(ctx, run.ID, m); err != nil {
		return api.Run{}, err
	}
	if err := s.story.InitBeats(ctx, run.ID, m); err != nil {
		return api.Run{}, err
	}
	if err := s.chaos.Init(ctx, run.ID, m); err != nil {
		return api.Run{}, err
	}
	if err := s.seedPlayers(ctx, run.ID, flockID, hostPlayerID, m, solo); err != nil {
		return api.Run{}, err
	}

	// Stage the module into the play area (preview → apply).
	if len(m.Staging.Namespaces) > 0 || len(m.Staging.Manifests) > 0 {
		preview, perr := s.staging.Preview(ctx, api.StagingPreviewRequest{ModuleSlug: m.Slug})
		if perr == nil {
			if _, aerr := s.staging.Apply(ctx, api.StagingApplyRequest{ModuleSlug: m.Slug, ConfirmationToken: preview.ConfirmationToken}); aerr != nil {
				return api.Run{}, aerr
			}
		}
	}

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

// Pause freezes the story clock and chaos; the cluster keeps running (host).
func (s *Service) Pause(ctx context.Context, runID string) error {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	return apperr.Wrap(s.st.Q.SetRunPaused(ctx, storegen.SetRunPausedParams{Paused: 1, ID: runID}))
}

// Resume resumes a paused run (host).
func (s *Service) Resume(ctx context.Context, runID string) error {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	return apperr.Wrap(s.st.Q.SetRunPaused(ctx, storegen.SetRunPausedParams{Paused: 0, ID: runID}))
}

// Advance skips a beat or jumps phase (host, FR-49).
func (s *Service) Advance(ctx context.Context, runID string, req api.RunAdvanceRequest) error {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	if req.ToPhase != nil {
		return s.setPhase(ctx, runID, *req.ToPhase)
	}
	return nil
}

// Weights resolves the scoring weights (variant override or module default).
func (s *Service) Weights(ctx context.Context, row storegen.Run) map[string]float64 {
	if row.ScoringVariant != nil {
		variants, err := s.content.ScoringVariants(ctx)
		if err == nil {
			for _, v := range variants {
				if v.Slug == *row.ScoringVariant {
					return map[string]float64{
						"speed": float64(v.Weights.Speed), "correctness": float64(v.Weights.Correctness),
						"cost": float64(v.Weights.Cost), "style": float64(v.Weights.Style),
						"learning": float64(v.Weights.Learning), "teamwork": float64(v.Weights.Teamwork),
					}
				}
			}
		}
	}
	m, err := s.content.InternalModule(ctx, row.ModuleSlug)
	if err != nil {
		return weightsMap(module.ScoringWeights{Speed: 1.0 / 6, Correctness: 1.0 / 6, Cost: 1.0 / 6, Style: 1.0 / 6, Learning: 1.0 / 6, Teamwork: 1.0 / 6})
	}
	return weightsMap(m.ScoringWeights)
}

func (s *Service) setPhase(ctx context.Context, runID string, phase api.RunPhase) error {
	if err := s.st.Q.SetRunPhase(ctx, storegen.SetRunPhaseParams{Phase: string(phase), ID: runID}); err != nil {
		return apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "run.phase", RunID: runID, Actor: "system",
		Payload: api.RunPhasePayload{RunId: runID, Phase: phase},
	})
	// Mirror the session phase to the active run.
	_ = s.session.SetPhase(ctx, api.SessionPhase(phase))
	if phase == api.RunPhaseEnded {
		_ = s.st.Q.SetRunEnded(ctx, storegen.SetRunEndedParams{EndedAt: ptrTime(time.Now()), ID: runID})
	}
	return nil
}

func (s *Service) initObjectives(ctx context.Context, runID string, m module.Module) error {
	for _, o := range m.Objectives {
		scope := o.Scope
		if scope == "" {
			scope = "flock"
		}
		if _, err := s.st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
			ID: o.ID, RunID: runID, Title: o.Title, Description: o.Description,
			Verb: o.Verb, Verification: o.Verification, State: "pending", Progress: 0,
			Weight: o.Weight, Scope: scope, AssignedRoleIds: jsonx.ToString(o.RoleIDs),
			Concepts: jsonx.ToString(o.Concepts), Secret: boolInt(o.Secret),
			CheckSpec: jsonx.ToString(o.Check),
		}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}

func (s *Service) seedPlayers(ctx context.Context, runID, flockID, hostPlayerID string, m module.Module, solo bool) error {
	members, err := s.st.Q.ListPlayersByFlock(ctx, &flockID)
	if err != nil {
		return apperr.Wrap(err)
	}
	if solo && hostPlayerID != "" {
		members = nil
		if pl, perr := s.st.Q.GetPlayer(ctx, hostPlayerID); perr == nil {
			members = append(members, pl)
		}
	}
	roles := m.RecommendedRoles
	for i, pl := range members {
		role := pl.Role
		if len(roles) > 0 && (role == "intern" || role == "") {
			role = roles[i%len(roles)]
			_ = s.st.Q.SetPlayerRole(ctx, storegen.SetPlayerRoleParams{Role: role, ID: pl.ID})
		}
		if err := s.st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{
			RunID: runID, PlayerID: pl.ID, Role: role,
		}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}

func (s *Service) resolveFlock(ctx context.Context, flockID *string) (string, error) {
	if flockID != nil && *flockID != "" {
		if _, err := s.st.Q.GetFlock(ctx, *flockID); err != nil {
			return "", apperr.NotFound("flock-not-found", "no such flock")
		}
		return *flockID, nil
	}
	// Default flock: the first one, or create it.
	flocks, err := s.st.Q.ListFlocks(ctx)
	if err != nil {
		return "", apperr.Wrap(err)
	}
	if len(flocks) > 0 {
		return flocks[0].ID, nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	f, err := s.st.Q.CreateFlock(ctx, storegen.CreateFlockParams{
		ID: ids.New(), Name: "Default flock", HomeNamespaces: "[]", CreatedAt: now,
	})
	if err != nil {
		return "", apperr.Wrap(err)
	}
	return f.ID, nil
}

func (s *Service) playerCount(ctx context.Context, runID string) int {
	rp, err := s.st.Q.ListRunPlayers(ctx, runID)
	if err != nil {
		return 0
	}
	return len(rp)
}

func (s *Service) canSeeSecret(p httpx.Principal, o storegen.Objective) bool {
	if p.IsHost() {
		return true
	}
	return o.AssigneePlayerID != nil && *o.AssigneePlayerID == p.PlayerID
}

func mergeKnobs(base module.DifficultyKnobs, override api.DifficultyKnobs) module.DifficultyKnobs {
	if override.ConceptTier != nil {
		base.ConceptTier = *override.ConceptTier
	}
	if override.ChaosIntensity != nil {
		base.ChaosIntensity = *override.ChaosIntensity
	}
	if override.TimePressure != nil {
		base.TimePressure = *override.TimePressure
	}
	if override.InformationScarcity != nil {
		base.InformationScarcity = *override.InformationScarcity
	}
	if override.CoordinationComplexity != nil {
		base.CoordinationComplexity = *override.CoordinationComplexity
	}
	return base
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func intPtr(i int) *int { return &i }

func ptrTime(t time.Time) *string {
	s := t.UTC().Format(time.RFC3339)
	return &s
}
