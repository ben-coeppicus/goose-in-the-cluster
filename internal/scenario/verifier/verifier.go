// Package verifier verifies objectives against real cluster state (FR-16/31).
// Monitoring is the scoring authority: an objective verifies only when the
// cluster actually shows the fix. Declarations steer the story but never score
// on their own. Objectives are scored, never pass/fail (FR-34).
package verifier

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Engine verifies objectives.
type Engine struct {
	client  client.Client
	st      *store.Store
	bus     *events.Bus
	scoring *scoring.Service
}

// New builds the verifier.
func New(c client.Client, st *store.Store, bus *events.Bus, sc *scoring.Service) *Engine {
	return &Engine{client: c, st: st, bus: bus, scoring: sc}
}

// Result reports a verification pass.
type Result struct {
	AllVerified bool
	Verified    int
	Total       int
}

// VerifyRun evaluates all monitoring objectives for a run, updating progress
// and scoring. It returns whether every monitoring objective is verified.
func (e *Engine) VerifyRun(ctx context.Context, runID string, weights map[string]float64) (Result, error) {
	objectives, err := e.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return Result{}, err
	}
	res := Result{}
	totalWeight, verifiedWeight := 0.0, 0.0
	for _, o := range objectives {
		if o.Verification == string(api.VerificationModeDeclaration) {
			continue // declarations verify via the story layer
		}
		res.Total++
		totalWeight += o.Weight
		if o.State == string(api.ObjectiveStateVerified) {
			res.Verified++
			verifiedWeight += o.Weight
			continue
		}
		var check module.Check
		_ = jsonx.Unmarshal(o.CheckSpec, &check)
		progress, verified, evidence := e.evaluate(ctx, check)
		if verified {
			res.Verified++
			verifiedWeight += o.Weight
			now := time.Now().UTC().Format(time.RFC3339)
			if err := e.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
				State: "verified", Progress: 100, VerifiedAt: &now, Evidence: jsonx.ToString(evidence), ID: o.ID,
			}); err != nil {
				return res, err
			}
			_, _ = e.bus.Publish(ctx, events.Input{
				Type: "objective.verified", RunID: runID, Actor: "system",
				Payload: api.ObjectiveVerifiedPayload{ObjectiveId: o.ID, Evidence: evidence},
			})
		} else if progress > o.Progress {
			if err := e.st.Q.SetObjectiveProgress(ctx, storegen.SetObjectiveProgressParams{
				Progress: progress, ID: o.ID,
			}); err != nil {
				return res, err
			}
			_, _ = e.bus.Publish(ctx, events.Input{
				Type: "objective.progress", RunID: runID, Actor: "system",
				Payload: api.ObjectiveProgressPayload{
					ObjectiveId: o.ID, Progress: float32(progress), State: api.ObjectiveStateActive,
				},
			})
		}
	}
	res.AllVerified = res.Total > 0 && res.Verified == res.Total

	// Correctness = weighted fraction of verified objectives (FR-31).
	if totalWeight > 0 {
		correctness := verifiedWeight / totalWeight * 100
		players, err := e.st.Q.ListRunPlayers(ctx, runID)
		if err == nil {
			for _, rp := range players {
				_ = e.scoring.SetRaw(ctx, runID, rp.PlayerID, api.ScoringDimensionCorrectness, correctness)
			}
		}
	}
	return res, nil
}

// evaluate interprets a check spec against cluster state.
func (e *Engine) evaluate(ctx context.Context, check module.Check) (progress float64, verified bool, evidence []string) {
	p := check.Params
	ns, name := p["namespace"], p["name"]
	nn := types.NamespacedName{Namespace: ns, Name: name}
	switch check.Kind {
	case "deploymentHealthy":
		var d appsv1.Deployment
		if err := e.client.Get(ctx, nn, &d); err != nil {
			return 0, false, nil
		}
		desired := int32(1)
		if d.Spec.Replicas != nil {
			desired = *d.Spec.Replicas
		}
		if desired == 0 {
			return 100, true, []string{fmt.Sprintf("deployment %s scaled to 0 (suspended)", name)}
		}
		prog := float64(d.Status.ReadyReplicas) / float64(desired) * 100
		if d.Status.ReadyReplicas >= desired && desired > 0 {
			return 100, true, []string{fmt.Sprintf("deployment %s healthy (%d/%d ready)", name, d.Status.ReadyReplicas, desired)}
		}
		return prog, false, nil
	case "podRunning":
		var pod corev1.Pod
		if err := e.client.Get(ctx, nn, &pod); err != nil {
			return 0, false, nil
		}
		if pod.Status.Phase == corev1.PodRunning && podReady(pod) {
			return 100, true, []string{fmt.Sprintf("pod %s running and ready", name)}
		}
		return 25, false, nil
	case "cronjobSuspended":
		var cj batchv1.CronJob
		if err := e.client.Get(ctx, nn, &cj); err != nil {
			return 0, false, nil
		}
		if cj.Spec.Suspend != nil && *cj.Spec.Suspend {
			return 100, true, []string{fmt.Sprintf("cronjob %s suspended", name)}
		}
		return 0, false, nil
	case "secretRotated":
		var s corev1.Secret
		if err := e.client.Get(ctx, nn, &s); err != nil {
			return 0, false, nil
		}
		if s.Annotations["goose.dev/leaked"] == "true" {
			return 0, false, nil // still the leaked secret
		}
		if s.Annotations["goose.dev/rotated"] == "true" {
			return 100, true, []string{fmt.Sprintf("secret %s rotated", name)}
		}
		return 0, false, nil
	case "rbacTightened":
		obj := &unstructured.Unstructured{Object: map[string]any{}}
		obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "rbac.authorization.k8s.io", Version: "v1", Kind: "Role"})
		if err := e.client.Get(ctx, nn, obj); err != nil {
			return 0, false, nil
		}
		rules, _, _ := unstructured.NestedSlice(obj.Object, "rules")
		for _, r := range rules {
			rm, ok := r.(map[string]any)
			if !ok {
				continue
			}
			if hasWildcard(rm, "verbs") || hasWildcard(rm, "resources") {
				return 0, false, nil // still over-permissive
			}
		}
		return 100, true, []string{fmt.Sprintf("role %s tightened (no wildcard rules)", name)}
	case "networkPolicyExists":
		var np networkingv1.NetworkPolicy
		if err := e.client.Get(ctx, nn, &np); err != nil {
			if errors.IsNotFound(err) {
				return 0, false, nil
			}
			return 0, false, nil
		}
		return 100, true, []string{fmt.Sprintf("networkpolicy %s in place", name)}
	case "resourceLimitsSet":
		var d appsv1.Deployment
		if err := e.client.Get(ctx, nn, &d); err != nil {
			return 0, false, nil
		}
		for _, c := range d.Spec.Template.Spec.Containers {
			if c.Resources.Limits.Memory().IsZero() || c.Resources.Limits.Cpu().IsZero() {
				return 50, false, nil
			}
		}
		return 100, true, []string{fmt.Sprintf("deployment %s has resource limits", name)}
	default:
		return 0, false, nil
	}
}

func podReady(p corev1.Pod) bool {
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func hasWildcard(rule map[string]any, key string) bool {
	vals, _, _ := unstructured.NestedStringSlice(rule, key)
	for _, v := range vals {
		if v == "*" {
			return true
		}
	}
	return false
}
