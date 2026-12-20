package chaos

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Tune sets tier/budget/director mode (host, FR-49).
func (e *Engine) Tune(ctx context.Context, runID string, tier, budget *int, mode *string) error {
	run, err := e.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	var cs api.ChaosState
	_ = jsonx.Unmarshal(run.Chaos, &cs)
	var ds DirectorState
	_ = jsonx.Unmarshal(run.DirectorState, &ds)
	if tier != nil {
		cs.Tier = clampTier(*tier)
		ds.TierOverride = cs.Tier // the director honors the host until released
	}
	if budget != nil {
		ds.Budget = *budget
		if ds.Budget > ds.MaxBudget {
			ds.MaxBudget = ds.Budget
		}
		cs.BudgetRemaining = percent(ds.Budget, ds.MaxBudget)
	}
	if mode != nil {
		cs.DirectorMode = api.ChaosStateDirectorMode(*mode)
	}
	return apperr.Wrap(e.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: jsonx.ToString(cs), DirectorState: jsonx.ToString(ds), ID: runID,
	}))
}

// Freeze freezes chaos briefly (one-time intervention ability, FR-68).
func (e *Engine) Freeze(ctx context.Context, runID string, d time.Duration) error {
	run, err := e.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	var ds DirectorState
	_ = jsonx.Unmarshal(run.DirectorState, &ds)
	ds.FrozenUntil = time.Now().UTC().Add(d)
	return apperr.Wrap(e.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: run.Chaos, DirectorState: jsonx.ToString(ds), ID: runID,
	}))
}

// Defeat marks the goose defeated and emits the finale beat (FR-21).
func (e *Engine) Defeat(ctx context.Context, runID, finaleBeatID string) error {
	run, err := e.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	var ds DirectorState
	_ = jsonx.Unmarshal(run.DirectorState, &ds)
	if ds.Defeated {
		return nil
	}
	ds.Defeated = true
	if err := e.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: run.Chaos, DirectorState: jsonx.ToString(ds), ID: runID,
	}); err != nil {
		return apperr.Wrap(err)
	}
	_, _ = e.bus.Publish(ctx, events.Input{
		Type: "goose.defeated", RunID: runID, Actor: "system",
		Payload: api.GooseDefeatedPayload{FinaleBeatId: finaleBeatID},
	})
	return nil
}

// ContainAlert marks an incident contained (player counterplay) and undoes
// any reversible cluster artifact the incident planted (a false log, a DNS
// policy).
func (e *Engine) ContainAlert(ctx context.Context, alertID string) error {
	if alert, err := e.st.Q.GetChaosAlert(ctx, alertID); err == nil {
		if err := e.undoAlert(ctx, alert); err != nil {
			return apperr.Wrap(err)
		}
	}
	return apperr.Wrap(e.st.Q.ContainChaosAlert(ctx, storegen.ContainChaosAlertParams{
		ContainedAt: timex.Ptr(time.Now()), ID: alertID,
	}))
}

// Cleanup removes every artifact the run's incidents planted. It is best
// effort and idempotent; the engine calls it when the run settles.
func (e *Engine) Cleanup(ctx context.Context, runID string) error {
	alerts, err := e.st.Q.ListChaosAlerts(ctx, runID)
	if err != nil {
		return apperr.Wrap(err)
	}
	var firstErr error
	for _, a := range alerts {
		if err := e.undoAlert(ctx, a); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return apperr.Wrap(firstErr)
}

func (e *Engine) undoAlert(ctx context.Context, a storegen.ChaosAlert) error {
	run, err := e.st.Q.GetRun(ctx, a.RunID)
	if err != nil {
		return nil // the run is gone; nothing to undo against
	}
	in, ok := e.findIncident(ctx, run, a.IncidentID)
	if !ok {
		return nil
	}
	return e.undoPlanted(ctx, in)
}
