package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// TuneChaos tunes tier/budget/director mode (host, FR-49).
func (s *Service) TuneChaos(ctx context.Context, runID string, req api.ChaosTuneRequest) error {
	var mode *string
	if req.DirectorMode != nil {
		m := string(*req.DirectorMode)
		mode = &m
	}
	return s.chaos.Tune(ctx, runID, req.Tier, req.BudgetRemaining, mode)
}

// Assist delivers an extra hint / narrator nudge (host, FR-49).
func (s *Service) Assist(ctx context.Context, runID string, req api.AssistRequest) error {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	note := "Honkbert nudges the flock along."
	if req.Note != nil && *req.Note != "" {
		note = *req.Note
	}
	_, err := s.story.Narrate(ctx, runID, "honkbert", note, "warm")
	return err
}

// Reset wipes the play area and restages the module (host, FR-13).
func (s *Service) Reset(ctx context.Context, runID string) (api.ResetResult, error) {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.ResetResult{}, apperr.NotFound("run-not-found", "no such run")
	}
	res, err := s.staging.Reset(ctx, runID)
	if err != nil {
		return api.ResetResult{}, err
	}
	m, merr := s.content.InternalModule(ctx, row.ModuleSlug)
	if merr == nil && (len(m.Staging.Namespaces) > 0 || len(m.Staging.Manifests) > 0) {
		_ = s.stageForRun(ctx, runID, m, nil)
	}
	return res, nil
}

// FireManualIncident fires an incident manually (host plays the goose, FR-47).
func (s *Service) FireManualIncident(ctx context.Context, runID string, req api.ManualIncidentRequest) error {
	target := ""
	if req.TargetRef != nil {
		target = *req.TargetRef
	}
	return s.chaos.FireManual(ctx, runID, req.IncidentId, target)
}

// InjectBeat improvises a narrator beat (host, FR-47).
func (s *Service) InjectBeat(ctx context.Context, runID string, req api.ManualBeatRequest) error {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	return s.story.InjectBeat(ctx, runID, req)
}

// SaveCliffhanger pauses a capstone day and saves the cliffhanger into campaign
// state (host, FR-39/107).
func (s *Service) SaveCliffhanger(ctx context.Context, runID string, req api.CliffhangerRequest) error {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	if row.CampaignSlug == nil {
		return apperr.BadRequest(apperr.CodeInvalidRequest, "run is not part of a campaign")
	}
	if err := s.Pause(ctx, runID); err != nil {
		return err
	}
	state, err := s.st.Q.GetCampaignState(ctx, *row.CampaignSlug)
	cliff := req.Text
	if err == nil {
		_, err = s.st.Q.UpsertCampaignState(ctx, storegen.UpsertCampaignStateParams{
			CampaignSlug: state.CampaignSlug, CurrentChapterID: state.CurrentChapterID,
			CompletedChapterIds: state.CompletedChapterIds, Scars: state.Scars,
			Standings: state.Standings, PlotThreads: state.PlotThreads, Cliffhanger: &cliff,
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		})
	} else {
		_, err = s.st.Q.UpsertCampaignState(ctx, storegen.UpsertCampaignStateParams{
			CampaignSlug: *row.CampaignSlug, CurrentChapterID: ptr.Deref(row.ChapterID),
			CompletedChapterIds: "[]", Scars: "[]", Standings: "{}", PlotThreads: "[]",
			Cliffhanger: &cliff, UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		})
	}
	if err != nil {
		return apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "cliffhanger.saved", RunID: runID, Actor: "system",
		Payload: api.CliffhangerSavedPayload{CampaignSlug: *row.CampaignSlug, Text: req.Text},
	})
	return nil
}

// MutePlayer mutes a player in table talk (host).
func (s *Service) MutePlayer(ctx context.Context, runID string, req api.MuteRequest) error {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	var until *string
	if req.DurationMinutes != nil {
		t := time.Now().UTC().Add(time.Duration(*req.DurationMinutes) * time.Minute).Format(time.RFC3339)
		until = &t
	}
	if err := s.st.Q.SetPlayerMuted(ctx, storegen.SetPlayerMutedParams{
		Muted: 1, MuteUntil: until, ID: req.PlayerId,
	}); err != nil {
		return apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "player.muted", RunID: runID, Actor: "system",
		Payload: api.PlayerMutedPayload{PlayerId: req.PlayerId},
	})
	return nil
}

// UnmutePlayer lifts a player's mute early, including a timed one (host).
func (s *Service) UnmutePlayer(ctx context.Context, runID, playerID string) error {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	if _, err := s.st.Q.GetPlayer(ctx, playerID); err != nil {
		return apperr.NotFound("player-not-found", "no such player")
	}
	if err := s.st.Q.SetPlayerMuted(ctx, storegen.SetPlayerMutedParams{
		Muted: 0, MuteUntil: nil, ID: playerID,
	}); err != nil {
		return apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "player.unmuted", RunID: runID, Actor: "system",
		Payload: api.PlayerUnmutedPayload{PlayerId: playerID},
	})
	return nil
}

// DeleteMessage tombstones a message: text cleared, replay keeps the fact (host).
func (s *Service) DeleteMessage(ctx context.Context, runID, messageID string) error {
	msg, err := s.st.Q.GetMessage(ctx, messageID)
	if err != nil || msg.RunID != runID {
		return apperr.NotFound("message-not-found", "no such message")
	}
	return apperr.Wrap(s.st.Q.TombstoneMessage(ctx, messageID))
}

// RevealSaboteur triggers the reveal now (host, FR-27): the endgame mix of
// accusation vote, objective race and reveal scoring resolves immediately and
// the hidden goose is unmasked to the table. The engine also resolves it
// automatically when the run reaches its reckoning.
func (s *Service) RevealSaboteur(ctx context.Context, runID string) error {
	_, saboteur, err := s.ResolveEndgame(ctx, runID)
	if err == nil && saboteur == "" {
		return apperr.BadRequest(apperr.CodeInvalidRequest, "this run has no hidden saboteur")
	}
	return err
}
