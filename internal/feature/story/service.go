package story

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	scenarioStory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service records player interaction with the story: declarations, hints,
// table talk and the accusation vote, and projects the live story state.
type Service struct {
	st       *store.Store
	bus      *events.Bus
	director *scenarioStory.Director
	content  *content.Service
	aid      AidRecorder
}

// AidRecorder scores cross-flock mutual aid at gatherings. The gathering
// service satisfies it; it is injected (see WithAid) to keep features decoupled.
type AidRecorder interface {
	RecordAid(ctx context.Context, kind gathering.AidKind, actorID, targetFlockID string) (float64, error)
}

// WithAid wires the gathering aid recorder so a finding shared with a player
// in another flock earns teamwork points (modes.md rule 5).
func (s *Service) WithAid(a AidRecorder) *Service {
	s.aid = a
	return s
}

// New builds the story service.
func New(st *store.Store, bus *events.Bus, director *scenarioStory.Director) *Service {
	return &Service{st: st, bus: bus, director: director}
}

// WithContent wires the content service so hints can draw on a module's
// authored objective hints; without it, hints fall back to generic nudges.
func (s *Service) WithContent(c *content.Service) *Service {
	s.content = c
	return s
}

// StoryState returns the current beat, narrator mood and recent narration
// (newest last). The upcoming scripted spine is host-only.
func (s *Service) StoryState(ctx context.Context, runID string, p httpx.Principal) (api.StoryState, error) {
	run, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.StoryState{}, apperr.NotFound("run-not-found", "no such run")
	}
	state := api.StoryState{
		RunId: run.ID, NarratorMood: api.NarratorMood(run.NarratorMood),
		Narration: []api.NarratorLine{},
	}
	if run.CurrentBeatID != nil {
		if row, berr := s.st.Q.GetBeat(ctx, *run.CurrentBeatID); berr == nil {
			b := beat(row)
			state.CurrentBeat = &b
		}
	}
	lines, err := s.st.Q.ListNarratorLines(ctx, storegen.ListNarratorLinesParams{RunID: runID, Limit: 50})
	if err != nil {
		return api.StoryState{}, apperr.Wrap(err)
	}
	// The query returns newest first; narration reads oldest → newest.
	for i := len(lines) - 1; i >= 0; i-- {
		state.Narration = append(state.Narration, narratorLine(lines[i]))
	}
	if p.IsHost() {
		if beats, berr := s.st.Q.ListBeatsByRun(ctx, runID); berr == nil {
			upcoming := []string{}
			for _, b := range beats {
				if b.RevealedAt == nil {
					upcoming = append(upcoming, b.ID)
				}
			}
			state.UpcomingBeatIds = &upcoming
		}
	}
	return state, nil
}

// CreateDeclaration records player-provided information that steers the story
// (FR-17). Declarations never earn points by themselves (FR-31); the narrator
// reacts with a truthful acknowledgment (FR-65).
func (s *Service) CreateDeclaration(ctx context.Context, runID, playerID string, req api.DeclarationRequest) (api.Declaration, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.Declaration{}, apperr.NotFound("run-not-found", "no such run")
	}
	if !req.Kind.Valid() {
		return api.Declaration{}, apperr.BadRequest(apperr.CodeInvalidRequest, "unknown declaration kind")
	}
	if req.Text == "" || len(req.Text) > 4000 {
		return api.Declaration{}, apperr.BadRequest(apperr.CodeInvalidRequest, "declaration text must be 1-4000 characters")
	}
	evidence := []string{}
	if req.Evidence != nil {
		evidence = *req.Evidence
	}
	row, err := s.st.Q.CreateDeclaration(ctx, storegen.CreateDeclarationParams{
		ID: ids.New(), RunID: runID, PlayerID: playerID, Kind: string(req.Kind),
		Text: req.Text, TargetPlayerID: req.TargetPlayerId, ChoiceID: req.ChoiceId,
		Evidence: jsonx.ToString(evidence), At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.Declaration{}, apperr.Wrap(err)
	}
	decl := declaration(row)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "declaration.new", RunID: runID, Actor: playerID,
		Payload: api.DeclarationPayload{Declaration: decl, Type: api.DeclarationPayloadTypeDeclarationNew},
	})
	s.recordSharedFinding(ctx, playerID, req)
	// The story engine reacts; the response never claims verification.
	line, nerr := s.director.Narrate(ctx, runID, "honkbert", declarationResponse(req.Kind), "warm")
	if nerr == nil {
		resp := jsonx.ToString(line)
		if uerr := s.st.Q.UpdateDeclarationStatus(ctx, storegen.UpdateDeclarationStatusParams{
			Status: string(api.ActedUpon), Response: &resp, ID: row.ID,
		}); uerr == nil {
			decl.Status = api.ActedUpon
			decl.Response = &line
		}
	}
	return decl, nil
}

// ListDeclarations returns the run's declarations in order.
func (s *Service) ListDeclarations(ctx context.Context, runID string) ([]api.Declaration, error) {
	rows, err := s.st.Q.ListDeclarations(ctx, runID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Declaration, 0, len(rows))
	for _, r := range rows {
		out = append(out, declaration(r))
	}
	return out, nil
}

// declarationResponse is a truthful narrator acknowledgment per kind.
func declarationResponse(kind api.DeclarationKind) string {
	switch kind {
	case api.DeclarationKindAccusation:
		return "Honkbert raises an eyebrow at your accusation. The flock will weigh it."
	case api.DeclarationKindChoice:
		return "Honkbert accepts your choice, and the path forks accordingly."
	case api.DeclarationKindDeduction:
		return "Honkbert weighs your deduction. Clever — but the cluster must still prove it."
	default:
		return "Honkbert logs your finding and tilts his head. Noted."
	}
}

// recordSharedFinding scores a finding addressed to a player in another flock
// as mutual aid (best-effort; scoring never blocks the declaration).
func (s *Service) recordSharedFinding(ctx context.Context, playerID string, req api.DeclarationRequest) {
	if s.aid == nil || req.Kind != api.DeclarationKindFinding || req.TargetPlayerId == nil {
		return
	}
	target, err := s.st.Q.GetPlayer(ctx, *req.TargetPlayerId)
	if err != nil || target.FlockID == nil {
		return
	}
	_, _ = s.aid.RecordAid(ctx, gathering.AidFinding, playerID, *target.FlockID)
}
