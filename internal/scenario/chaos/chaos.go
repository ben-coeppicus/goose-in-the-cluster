// Package chaos is the chaos goose engine (FR-19/20/21): a governed budget,
// escalation tiers, and an adaptive director that reads player performance.
// Incidents are real cluster mutations across the four mischief layers. The
// goose can be defeated — a story beat, not a hard stop.
package chaos

import (
	"context"
	"math/rand"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/runclock"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Engine drives chaos for live runs.
type Engine struct {
	client client.Client
	st     *store.Store
	bus    *events.Bus
	packs  func(ctx context.Context, slug string) (pkgchaos.Pack, error)
	rng    *rand.Rand
}

// New builds the chaos engine. packs resolves a chaos pack by slug.
func New(c client.Client, st *store.Store, bus *events.Bus, packs func(context.Context, string) (pkgchaos.Pack, error)) *Engine {
	return &Engine{client: c, st: st, bus: bus, packs: packs, rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

// Init sets the starting chaos state for a run from the module.
func (e *Engine) Init(ctx context.Context, runID string, m module.Module) error {
	budget := m.Chaos.Budget
	if budget <= 0 {
		budget = 100
	}
	mode := m.Chaos.DirectorMode
	if mode == "" {
		mode = "adaptive"
	}
	ds := DirectorState{Budget: budget, MaxBudget: budget, LastTier: 1, LastRegenAt: time.Now().UTC()}
	cs := api.ChaosState{Tier: 1, BudgetRemaining: 100, DirectorMode: api.ChaosStateDirectorMode(mode)}
	return apperr.Wrap(e.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: jsonx.ToString(cs), DirectorState: jsonx.ToString(ds), ID: runID,
	}))
}

// Tick advances budget regen, escalation, and (adaptive) incident selection.
// performance (0..1) is the verified fraction of monitored objectives: the
// director pushes a cruising flock and eases off a struggling one (FR-20).
func (e *Engine) Tick(ctx context.Context, run storegen.Run, m module.Module, performance float64) error {
	var ds DirectorState
	if err := jsonx.Unmarshal(run.DirectorState, &ds); err != nil {
		return apperr.Wrap(err)
	}
	var cs api.ChaosState
	if err := jsonx.Unmarshal(run.Chaos, &cs); err != nil {
		return apperr.Wrap(err)
	}
	if ds.Defeated || run.Paused != 0 {
		return nil
	}
	wall := time.Now().UTC()
	if wall.Before(ds.FrozenUntil) {
		return nil // intervention: chaos frozen briefly
	}
	// Everything below runs on the pause-aware play clock, so time spent
	// paused never advances tiers, refills or the fire cadence.
	now := runclock.PlayNow(run, wall)
	ds.LastRegenAt = clampTo(ds.LastRegenAt, now)
	ds.LastFireAt = clampTo(ds.LastFireAt, now)

	regenBudget(&ds, now, m.Chaos.RegenPerMinute)

	elapsed := runclock.ActiveElapsed(run, wall)
	base := timeTier(m.Chaos.TierThresholds, int(elapsed.Minutes()))
	tier := effectiveTier(base, performance, elapsed, ds.TierOverride)
	if tier != cs.Tier {
		cs.Tier = tier
		_, _ = e.bus.Publish(ctx, events.Input{
			Type: "chaos.tier", RunID: run.ID, Actor: "goose",
			Payload: api.ChaosTierPayload{Tier: tier, BudgetRemaining: percent(ds.Budget, ds.MaxBudget)},
		})
	}
	ds.LastTier = tier

	if cs.DirectorMode == api.ChaosStateDirectorModeAdaptive {
		perf := performance
		if elapsed < warmup {
			perf = neutralPerformance
		}
		if now.Sub(ds.LastFireAt) >= fireInterval(tier, perf, intensityOf(run)) {
			if incident, ok := e.pickIncident(ctx, run, m, tier, ds); ok {
				if err := e.fire(ctx, run.ID, incident, &ds); err == nil {
					ds.LastFireAt = now
				}
			}
		}
	}

	cs.BudgetRemaining = percent(ds.Budget, ds.MaxBudget)
	cs.LastIncidentAt = timex.OrNil(ds.LastFireAt)
	return apperr.Wrap(e.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: jsonx.ToString(cs), DirectorState: jsonx.ToString(ds), ID: run.ID,
	}))
}

// FireManual fires a specific incident (host plays the goose, FR-47).
func (e *Engine) FireManual(ctx context.Context, runID, incidentID, targetRef string) error {
	var run storegen.Run
	run, err := e.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.NotFound("run-not-found", "no such run")
	}
	var ds DirectorState
	_ = jsonx.Unmarshal(run.DirectorState, &ds)
	incident, ok := e.findIncident(ctx, run, incidentID)
	if !ok {
		return apperr.NotFound("incident-not-found", "no such incident: "+incidentID)
	}
	if targetRef != "" {
		incident.Effect.Params = withTarget(incident.Effect.Params, targetRef)
	}
	if err := e.fire(ctx, runID, incident, &ds); err != nil {
		return err
	}
	ds.LastFireAt = runclock.PlayNow(run, time.Now().UTC())
	return apperr.Wrap(e.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: run.Chaos, DirectorState: jsonx.ToString(ds), ID: runID,
	}))
}

// fire applies an incident's effect, records an alert, deducts budget, emits.
func (e *Engine) fire(ctx context.Context, runID string, in pkgchaos.Incident, ds *DirectorState) error {
	if in.Cost > ds.Budget {
		return apperr.Conflict("chaos-budget", "insufficient chaos budget")
	}
	target, err := e.applyEffect(ctx, in)
	if err != nil {
		return err
	}
	ds.Budget -= in.Cost
	ds.FiredCount++
	ds.FiredIDs = append(ds.FiredIDs, in.ID)
	if ds.LayerCounts == nil {
		ds.LayerCounts = map[string]int{}
	}
	ds.LayerCounts[in.Layer]++
	severity := in.Severity
	if severity == "" {
		severity = "medium"
	}
	alert, err := e.st.Q.CreateChaosAlert(ctx, storegen.CreateChaosAlertParams{
		ID: ids.New(), RunID: runID, IncidentID: in.ID, Layer: in.Layer, Severity: severity,
		Title: in.Title, TargetRef: ptr.OrNil(target), Status: "active",
		FiredAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return apperr.Wrap(err)
	}
	_, _ = e.bus.Publish(ctx, events.Input{
		Type: "chaos.incident", RunID: runID, Actor: "goose",
		Payload: api.ChaosIncidentPayload{
			IncidentId: in.ID, Layer: api.ChaosLayer(in.Layer), Title: in.Title,
			Severity: api.ChaosIncidentPayloadSeverity(severity), TargetRef: ptr.OrNil(target),
		},
	})
	_ = alert
	return nil
}
