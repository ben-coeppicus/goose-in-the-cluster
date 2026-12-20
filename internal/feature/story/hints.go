package story

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	scenarioStory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// RequestHint delivers a hint on tap (FR-43). Hints are free; usage is recorded
// for the debrief (FR-51). The level defaults to the next unused 1-3.
func (s *Service) RequestHint(ctx context.Context, runID, playerID string, req api.HintRequest) (api.Hint, error) {
	run, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.Hint{}, apperr.NotFound("run-not-found", "no such run")
	}
	level := 0
	if req.Level != nil {
		level = *req.Level
		if level < 1 || level > 3 {
			return api.Hint{}, apperr.BadRequest(apperr.CodeInvalidRequest, "hint level must be between 1 and 3")
		}
	} else {
		level = s.nextHintLevel(ctx, runID, playerID, req.ObjectiveId)
	}
	text, scarcity := s.hintText(ctx, run, req.ObjectiveId, level)
	// Directness scales with chaos and difficulty (FR-59): the hint gets more
	// oblique but its substance is never altered (FR-65).
	dir := scenarioStory.DirectnessFor(api.NarratorMood(run.NarratorMood), scarcity)
	text = scenarioStory.ShapeHint(text, level, dir, runID+playerID)
	row, err := s.st.Q.CreateHint(ctx, storegen.CreateHintParams{
		ID: ids.New(), RunID: runID, PlayerID: playerID, ObjectiveID: req.ObjectiveId,
		Level: int64(level), Text: text, At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.Hint{}, apperr.Wrap(err)
	}
	_ = s.st.Q.IncrementHintsUsed(ctx, storegen.IncrementHintsUsedParams{RunID: runID, PlayerID: playerID})
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "hint.available", RunID: runID, Visibility: "player", PlayerID: playerID, Actor: playerID,
		Payload: api.HintAvailablePayload{HintId: row.ID, ObjectiveId: row.ObjectiveID, Type: api.HintAvailablePayloadTypeHintAvailable},
	})
	return hint(row), nil
}

// ListHints returns hints: a player sees their own, the host sees all.
func (s *Service) ListHints(ctx context.Context, runID string, p httpx.Principal) ([]api.Hint, error) {
	var rows []storegen.Hint
	var err error
	switch {
	case p.IsHost():
		rows, err = s.st.Q.ListHints(ctx, runID)
	case p.PlayerID != "":
		rows, err = s.st.Q.ListHintsByPlayer(ctx, storegen.ListHintsByPlayerParams{RunID: runID, PlayerID: p.PlayerID})
	default:
		return []api.Hint{}, nil
	}
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Hint, 0, len(rows))
	for _, r := range rows {
		out = append(out, hint(r))
	}
	return out, nil
}

// nextHintLevel picks the lowest unused level (1-3) for the player, scoped to
// the objective when one is given; once all are used it stays at 3.
func (s *Service) nextHintLevel(ctx context.Context, runID, playerID string, objectiveID *string) int {
	used := map[int]bool{}
	rows, err := s.st.Q.ListHintsByPlayer(ctx, storegen.ListHintsByPlayerParams{RunID: runID, PlayerID: playerID})
	if err == nil {
		for _, h := range rows {
			if objectiveID != nil && (h.ObjectiveID == nil || *h.ObjectiveID != *objectiveID) {
				continue
			}
			used[int(h.Level)] = true
		}
	}
	for l := 1; l <= 3; l++ {
		if !used[l] {
			return l
		}
	}
	return 3
}

// hintText prefers the module's authored objective hint for the level, falling
// back to a generic nudge when content is unavailable. It also returns the
// module's information-scarcity knob, which scales the narrator's directness.
func (s *Service) hintText(ctx context.Context, run storegen.Run, objectiveID *string, level int) (string, int) {
	if s.content == nil {
		return genericHint(level), 0
	}
	m, err := s.content.InternalModule(ctx, run.ModuleSlug)
	if err != nil {
		return genericHint(level), 0
	}
	scarcity := m.DifficultyKnobs.InformationScarcity
	if objectiveID != nil {
		for _, o := range m.Objectives {
			if o.ID == *objectiveID && level >= 1 && level <= len(o.Hints) {
				return o.Hints[level-1], scarcity
			}
		}
	}
	return genericHint(level), scarcity
}

func genericHint(level int) string {
	switch level {
	case 1:
		return "Honkbert nudges: re-read the objective and check the obvious suspects first."
	case 2:
		return "Honkbert leans in: compare the live cluster state against what the objective asks for."
	default:
		return "Honkbert nearly whispers: the fix is one careful step away — verify, then act."
	}
}
