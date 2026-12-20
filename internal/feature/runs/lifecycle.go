package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Pause freezes the story clock and chaos; the cluster keeps running (host).
// The pause start is recorded so time budgets can exclude paused time.
func (s *Service) Pause(ctx context.Context, runID string) error {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	if row.Paused != 0 {
		return nil
	}
	return apperr.Wrap(s.st.Q.SetRunPauseClock(ctx, storegen.SetRunPauseClockParams{
		Paused: 1, PausedAt: timex.Ptr(time.Now()), PausedSeconds: row.PausedSeconds, ID: runID,
	}))
}

// Resume resumes a paused run (host), folding the pause into the run's
// accumulated paused seconds.
func (s *Service) Resume(ctx context.Context, runID string) error {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	if row.Paused == 0 {
		return nil
	}
	total := row.PausedSeconds
	if row.PausedAt != nil {
		total += int64(time.Since(timex.Parse(*row.PausedAt)).Seconds())
	}
	return apperr.Wrap(s.st.Q.SetRunPauseClock(ctx, storegen.SetRunPauseClockParams{
		Paused: 0, PausedAt: nil, PausedSeconds: total, ID: runID,
	}))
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
		_ = s.st.Q.SetRunEnded(ctx, storegen.SetRunEndedParams{EndedAt: timex.Ptr(time.Now()), ID: runID})
	}
	return nil
}
