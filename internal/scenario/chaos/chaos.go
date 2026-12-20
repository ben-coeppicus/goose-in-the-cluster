// Package chaos is the chaos goose engine (FR-19/20/21): a governed budget,
// escalation tiers, and an adaptive director that reads player performance.
// Incidents are real cluster mutations across the four mischief layers. The
// goose can be defeated — a story beat, not a hard stop.
package chaos

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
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

// DirectorState is the engine's private chaos bookkeeping (runs.director_state).
type DirectorState struct {
	Budget      int       `json:"budget"`
	MaxBudget   int       `json:"maxBudget"`
	LastFireAt  time.Time `json:"lastFireAt"`
	FiredCount  int       `json:"firedCount"`
	Defeated    bool      `json:"defeated"`
	FrozenUntil time.Time `json:"frozenUntil"`
	LastTier    int       `json:"lastTier"`
}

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
	ds := DirectorState{Budget: budget, MaxBudget: budget, LastTier: 1}
	cs := api.ChaosState{Tier: 1, BudgetRemaining: 100, DirectorMode: api.ChaosStateDirectorMode(mode)}
	return apperr.Wrap(e.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: jsonx.ToString(cs), DirectorState: jsonx.ToString(ds), ID: runID,
	}))
}

// Tick advances budget regen, escalation, and (adaptive) incident selection.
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
	now := time.Now().UTC()
	if now.Before(ds.FrozenUntil) {
		return nil // intervention: chaos frozen briefly
	}

	// Budget regen.
	regen := m.Chaos.RegenPerMinute
	if regen <= 0 {
		regen = 5
	}
	if now.Sub(ds.LastFireAt) >= time.Minute {
		ds.Budget += regen
		if ds.Budget > ds.MaxBudget {
			ds.Budget = ds.MaxBudget
		}
	}

	// Escalation tier by elapsed minutes.
	started := parseTime(run.StartedAt)
	elapsed := int(now.Sub(started).Minutes())
	tier := 1
	for t, threshold := range m.Chaos.TierThresholds {
		if elapsed >= threshold && t > tier {
			tier = t
		}
	}
	if tier > 5 {
		tier = 5
	}
	if tier != cs.Tier {
		cs.Tier = tier
		_, _ = e.bus.Publish(ctx, events.Input{
			Type: "chaos.tier", RunID: run.ID, Actor: "goose",
			Payload: api.ChaosTierPayload{Tier: tier, BudgetRemaining: percent(ds.Budget, ds.MaxBudget)},
		})
	}

	// Adaptive director: ease off when the flock is drowning (low performance),
	// strike when they are coasting. Manual mode leaves firing to the host.
	if cs.DirectorMode == api.ChaosStateDirectorModeAdaptive {
		interval := fireInterval(tier, performance)
		if now.Sub(ds.LastFireAt) >= interval {
			incident, ok := e.pickIncident(ctx, m, cs.Tier, ds.Budget)
			if ok {
				if err := e.fire(ctx, run.ID, incident, &ds); err == nil {
					ds.LastFireAt = now
				}
			}
		}
	}

	cs.BudgetRemaining = percent(ds.Budget, ds.MaxBudget)
	cs.LastIncidentAt = timePtr(ds.LastFireAt)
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
	ds.LastFireAt = time.Now().UTC()
	return apperr.Wrap(e.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: run.Chaos, DirectorState: jsonx.ToString(ds), ID: runID,
	}))
}

// fire applies an incident's effect, records an alert, deducts budget, emits.
func (e *Engine) fire(ctx context.Context, runID string, in pkgchaos.Incident, ds *DirectorState) error {
	if in.Cost > ds.Budget {
		return apperr.Conflict("chaos-budget", "insufficient chaos budget")
	}
	target, err := e.applyEffect(ctx, in.Effect)
	if err != nil {
		return err
	}
	ds.Budget -= in.Cost
	ds.FiredCount++
	severity := in.Severity
	if severity == "" {
		severity = "medium"
	}
	alert, err := e.st.Q.CreateChaosAlert(ctx, storegen.CreateChaosAlertParams{
		ID: ids.New(), RunID: runID, IncidentID: in.ID, Layer: in.Layer, Severity: severity,
		Title: in.Title, TargetRef: strPtr(target), Status: "active",
		FiredAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return apperr.Wrap(err)
	}
	_, _ = e.bus.Publish(ctx, events.Input{
		Type: "chaos.incident", RunID: runID, Actor: "goose",
		Payload: api.ChaosIncidentPayload{
			IncidentId: in.ID, Layer: api.ChaosLayer(in.Layer), Title: in.Title,
			Severity: api.ChaosIncidentPayloadSeverity(severity), TargetRef: strPtr(target),
		},
	})
	_ = alert
	return nil
}

// applyEffect interprets the incident effect against the real cluster.
func (e *Engine) applyEffect(ctx context.Context, eff pkgchaos.Effect) (string, error) {
	p := eff.Params
	ns, name := p["namespace"], p["name"]
	target := fmt.Sprintf("%s/%s/%s", ns, effKindResource(eff.Kind), name)
	switch eff.Kind {
	case "scaleDown":
		replicas := int64(0)
		if r, ok := p["replicas"]; ok {
			_, _ = fmt.Sscanf(r, "%d", &replicas)
		}
		obj := &unstructured.Unstructured{Object: map[string]any{}}
		obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"})
		obj.SetName(name)
		obj.SetNamespace(ns)
		if err := e.client.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, obj); err != nil {
			return target, err
		}
		_ = unstructured.SetNestedField(obj.Object, replicas, "spec", "replicas")
		return target, e.client.Update(ctx, obj)
	case "deletePod":
		pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns}}
		if err := e.client.Delete(ctx, pod); err != nil && !errors.IsNotFound(err) {
			return target, err
		}
		return target, nil
	case "badConfig":
		cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns}}
		if err := e.client.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, cm); err != nil {
			return target, err
		}
		if cm.Data == nil {
			cm.Data = map[string]string{}
		}
		cm.Data["GOOSE_SABOTAGE"] = "true"
		return target, e.client.Update(ctx, cm)
	case "leakSecret":
		secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns}}
		if err := e.client.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, secret); err != nil {
			return target, err
		}
		if secret.Annotations == nil {
			secret.Annotations = map[string]string{}
		}
		secret.Annotations["goose.dev/leaked"] = "true"
		return target, e.client.Update(ctx, secret)
	case "overpermissiveRBAC":
		obj := &unstructured.Unstructured{Object: map[string]any{}}
		obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "rbac.authorization.k8s.io", Version: "v1", Kind: "Role"})
		obj.SetName(name)
		obj.SetNamespace(ns)
		if err := e.client.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, obj); err != nil {
			return target, err
		}
		_ = unstructured.SetNestedSlice(obj.Object, []any{map[string]any{
			"apiGroups": []any{"*"}, "resources": []any{"*"}, "verbs": []any{"*"},
		}}, "rules")
		return target, e.client.Update(ctx, obj)
	case "falseLog", "dnsTrouble":
		// Misinformation/infra: recorded as an alert; the narrative layer carries
		// the false clue. No destructive cluster mutation.
		return target, nil
	default:
		return target, nil
	}
}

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
		cs.Tier = *tier
	}
	if budget != nil {
		ds.Budget = *budget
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
		ContainedAt: ptrTime(time.Now()), ID: alertID,
	}))
}

func (e *Engine) pickIncident(ctx context.Context, m module.Module, tier, budget int) (pkgchaos.Incident, bool) {
	candidates := e.incidents(ctx, m)
	affordable := make([]pkgchaos.Incident, 0, len(candidates))
	for _, in := range candidates {
		if in.Cost <= budget && (in.MinTier == 0 || tier >= in.MinTier) {
			affordable = append(affordable, in)
		}
	}
	if len(affordable) == 0 {
		return pkgchaos.Incident{}, false
	}
	return affordable[e.rng.Intn(len(affordable))], true
}

func (e *Engine) findIncident(ctx context.Context, run storegen.Run, id string) (pkgchaos.Incident, bool) {
	// Resolve the incident across the run's chaos packs.
	packSlugs := jsonx.Strings(run.ChaosPacks)
	for _, slug := range packSlugs {
		p, err := e.packs(ctx, slug)
		if err != nil {
			continue
		}
		for _, in := range p.Incidents {
			if in.ID == id {
				return in, true
			}
		}
	}
	return pkgchaos.Incident{}, false
}

func (e *Engine) incidents(ctx context.Context, m module.Module) []pkgchaos.Incident {
	var out []pkgchaos.Incident
	for _, slug := range m.Chaos.Packs {
		p, err := e.packs(ctx, slug)
		if err != nil {
			continue
		}
		out = append(out, p.Incidents...)
	}
	return out
}

func fireInterval(tier int, performance float64) time.Duration {
	base := time.Duration(6-tier) * time.Minute // higher tier = more frequent
	if base < time.Minute {
		base = time.Minute
	}
	// Adaptive: ease off when performance is low (flock drowning).
	if performance < 0.3 {
		base *= 2
	}
	return base
}

func percent(budget, maxBudget int) int {
	if maxBudget <= 0 {
		return 0
	}
	return budget * 100 / maxBudget
}

func effKindResource(kind string) string {
	switch kind {
	case "scaleDown":
		return "Deployment"
	case "deletePod":
		return "Pod"
	case "badConfig":
		return "ConfigMap"
	case "leakSecret":
		return "Secret"
	case "overpermissiveRBAC":
		return "Role"
	default:
		return "Resource"
	}
}

func withTarget(params map[string]string, target string) map[string]string {
	out := map[string]string{}
	for k, v := range params {
		out[k] = v
	}
	// target is namespace/kind/name
	parts := strings.Split(target, "/")
	if len(parts) == 3 {
		out["namespace"], out["name"] = parts[0], parts[2]
	}
	return out
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func ptrTime(t time.Time) *string {
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
