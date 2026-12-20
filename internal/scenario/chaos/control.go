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

// ContainAlert marks an incident contained (player counterplay).
func (e *Engine) ContainAlert(ctx context.Context, alertID string) error {
	return apperr.Wrap(e.st.Q.ContainChaosAlert(ctx, storegen.ContainChaosAlertParams{
		ContainedAt: timex.Ptr(time.Now()), ID: alertID,
	}))
}
