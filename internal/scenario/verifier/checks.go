package verifier

import (
	"context"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Outcome is one check's reading of real cluster state. Evidence is the proof
// when verified; Gaps name what is still wrong when it is not (FR-34: the
// debrief shows what slipped and why).
type Outcome struct {
	Progress float64
	Verified bool
	Evidence []string
	Gaps     []string
}

func pass(format string, a ...any) Outcome {
	return Outcome{Progress: 100, Verified: true, Evidence: []string{fmt.Sprintf(format, a...)}}
}

func gap(progress float64, format string, a ...any) Outcome {
	return Outcome{Progress: progress, Gaps: []string{fmt.Sprintf(format, a...)}}
}

// evaluate interprets a check spec against cluster state. Unknown kinds and
// "declaration" checks never verify: declarations alone earn nothing (FR-31).
func (e *Engine) evaluate(ctx context.Context, check module.Check) Outcome {
	p := check.Params
	name := p["name"]
	nn := types.NamespacedName{Namespace: p["namespace"], Name: name}
	switch check.Kind {
	case "deploymentHealthy":
		return e.deploymentHealthy(ctx, nn)
	case "podRunning":
		return e.podRunning(ctx, nn)
	case "cronjobSuspended":
		var cj batchv1.CronJob
		if err := e.client.Get(ctx, nn, &cj); err != nil {
			return gap(0, "cronjob %s not found", name)
		}
		if cj.Spec.Suspend != nil && *cj.Spec.Suspend {
			return pass("cronjob %s suspended", name)
		}
		return gap(0, "cronjob %s is still running", name)
	case "secretRotated":
		return e.secretRotated(ctx, nn)
	case "rbacTightened":
		return e.rbacTightened(ctx, nn)
	case "networkPolicyExists":
		var np networkingv1.NetworkPolicy
		if err := e.client.Get(ctx, nn, &np); err != nil {
			return gap(0, "networkpolicy %s is missing", name)
		}
		return pass("networkpolicy %s in place", name)
	case "resourceLimitsSet":
		return e.resourceLimitsSet(ctx, nn, p)
	case "securityAudit":
		return e.securityAudit(ctx, p)
	default:
		return gap(0, "no monitoring evidence for check %q", check.Kind)
	}
}

// evaluateKind runs a single named check, for composite checks such as the audit.
func (e *Engine) evaluateKind(ctx context.Context, kind, ns, name string) Outcome {
	return e.evaluate(ctx, module.Check{Kind: kind, Params: map[string]string{"namespace": ns, "name": name}})
}

func (e *Engine) deploymentHealthy(ctx context.Context, nn types.NamespacedName) Outcome {
	var d appsv1.Deployment
	if err := e.client.Get(ctx, nn, &d); err != nil {
		if !apierrors.IsNotFound(err) {
			return gap(0, "deployment %s could not be read: %v", nn.Name, err)
		}
		// Stateful workloads (the capstone's ledger) are checked by the same kind.
		var sts appsv1.StatefulSet
		if e.client.Get(ctx, nn, &sts) == nil {
			return e.statefulSetHealthy(ctx, &sts)
		}
		return gap(0, "deployment %s not found", nn.Name)
	}
	desired := int32(1)
	if d.Spec.Replicas != nil {
		desired = *d.Spec.Replicas
	}
	if desired == 0 {
		return gap(0, "deployment %s is scaled to 0: nothing is serving", nn.Name)
	}
	// A real Deployment carries a generation: its status must have caught up
	// and the rollout must be complete, or "ready" may just be the old pods
	// still serving behind a stuck update (fixtures without one skip this).
	if d.Generation > 0 {
		if d.Status.ObservedGeneration < d.Generation {
			return gap(0, "deployment %s: the latest change has not been rolled out yet", nn.Name)
		}
		if d.Status.UpdatedReplicas < desired || d.Status.Replicas > desired {
			return gap(float64(d.Status.UpdatedReplicas)/float64(desired)*100,
				"deployment %s is mid-rollout (%d/%d updated, %d pods total)", nn.Name, d.Status.UpdatedReplicas, desired, d.Status.Replicas)
		}
	}
	if d.Status.ReadyReplicas >= desired {
		if stable, total := e.stablePods(ctx, d); total > 0 && stable < int(desired) {
			// Ready between crashes is not healthy: the restarts must have stopped.
			return gap(float64(stable)/float64(desired)*100,
				"deployment %s reports %d/%d ready but only %d pods have stayed up for %s (still restarting?)",
				nn.Name, d.Status.ReadyReplicas, desired, stable, stableFor)
		}
		return pass("deployment %s healthy (%d/%d ready)", nn.Name, d.Status.ReadyReplicas, desired)
	}
	return gap(float64(d.Status.ReadyReplicas)/float64(desired)*100,
		"deployment %s has %d/%d replicas ready", nn.Name, d.Status.ReadyReplicas, desired)
}

// statefulSetHealthy mirrors deploymentHealthy: replicas ready, the rollout
// finished, and the pods stable rather than ready between crashes.
func (e *Engine) statefulSetHealthy(ctx context.Context, s *appsv1.StatefulSet) Outcome {
	desired := int32(1)
	if s.Spec.Replicas != nil {
		desired = *s.Spec.Replicas
	}
	if desired == 0 {
		return gap(0, "statefulset %s is scaled to 0: nothing is serving", s.Name)
	}
	if s.Generation > 0 && s.Status.ObservedGeneration < s.Generation {
		return gap(0, "statefulset %s: the latest change has not been rolled out yet", s.Name)
	}
	if s.Status.UpdateRevision != "" && s.Status.CurrentRevision != s.Status.UpdateRevision {
		return gap(float64(s.Status.UpdatedReplicas)/float64(desired)*100,
			"statefulset %s: the latest change has not been rolled out yet (revision %s, wanted %s)", s.Name, s.Status.CurrentRevision, s.Status.UpdateRevision)
	}
	if s.Status.ReadyReplicas < desired {
		return gap(float64(s.Status.ReadyReplicas)/float64(desired)*100,
			"statefulset %s has %d/%d replicas ready", s.Name, s.Status.ReadyReplicas, desired)
	}
	if s.Spec.Selector != nil {
		if stable, total := e.stablePodsFor(ctx, s.Namespace, s.Spec.Selector.MatchLabels); total > 0 && stable < int(desired) {
			return gap(float64(stable)/float64(desired)*100,
				"statefulset %s reports %d/%d ready but only %d pods have stayed up for %s (still restarting?)", s.Name, s.Status.ReadyReplicas, desired, stable, stableFor)
		}
	}
	return pass("statefulset %s healthy (%d/%d ready)", s.Name, s.Status.ReadyReplicas, desired)
}

func (e *Engine) rbacTightened(ctx context.Context, nn types.NamespacedName) Outcome {
	obj := &unstructured.Unstructured{Object: map[string]any{}}
	obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "rbac.authorization.k8s.io", Version: "v1", Kind: "Role"})
	if err := e.client.Get(ctx, nn, obj); err != nil {
		return gap(0, "role %s not found", nn.Name)
	}
	rules, _, _ := unstructured.NestedSlice(obj.Object, "rules")
	for _, r := range rules {
		rm, ok := r.(map[string]any)
		if ok && (hasWildcard(rm, "verbs") || hasWildcard(rm, "resources")) {
			return gap(0, "role %s still has wildcard rules", nn.Name)
		}
	}
	return pass("role %s tightened (no wildcard rules)", nn.Name)
}

// resourceLimitsSet passes when every container has cpu and memory limits and,
// when the check carries them, the memory limit sits inside [minMemory,
// maxMemory]: big enough for real load, not over-provisioned (Fleet Fever).
func (e *Engine) resourceLimitsSet(ctx context.Context, nn types.NamespacedName, params map[string]string) Outcome {
	var d appsv1.Deployment
	if err := e.client.Get(ctx, nn, &d); err != nil {
		return gap(0, "deployment %s not found", nn.Name)
	}
	minMem, hasMin := parseQuantity(params["minMemory"])
	maxMem, hasMax := parseQuantity(params["maxMemory"])
	for _, c := range d.Spec.Template.Spec.Containers {
		mem := c.Resources.Limits.Memory()
		if mem.IsZero() || c.Resources.Limits.Cpu().IsZero() {
			return gap(50, "container %s in %s lacks cpu/memory limits", c.Name, nn.Name)
		}
		if hasMin && mem.Cmp(minMem) < 0 {
			return gap(50, "container %s in %s: memory limit %s is too low for the real load (need at least %s)", c.Name, nn.Name, mem.String(), minMem.String())
		}
		if hasMax && mem.Cmp(maxMem) > 0 {
			return gap(50, "container %s in %s: memory limit %s is over-provisioned (stay under %s)", c.Name, nn.Name, mem.String(), maxMem.String())
		}
	}
	return pass("deployment %s has right-sized resource limits", nn.Name)
}

func parseQuantity(s string) (resource.Quantity, bool) {
	if s == "" {
		return resource.Quantity{}, false
	}
	q, err := resource.ParseQuantity(s)
	return q, err == nil
}

// podRunning passes when the named pod — or, since Deployment pods have
// generated names, any pod labelled app=<name> — is Running and Ready.
func (e *Engine) podRunning(ctx context.Context, nn types.NamespacedName) Outcome {
	now := time.Now()
	var pod corev1.Pod
	if err := e.client.Get(ctx, nn, &pod); err == nil {
		if pod.Status.Phase == corev1.PodRunning && podReady(pod) && podStable(pod, now) {
			return pass("pod %s running and ready", nn.Name)
		}
		return gap(25, "pod %s is not running and ready (or still restarting)", nn.Name)
	}
	var list corev1.PodList
	if err := e.client.List(ctx, &list, client.InNamespace(nn.Namespace), client.MatchingLabels{"app": nn.Name}); err != nil || len(list.Items) == 0 {
		return gap(0, "pod %s not found", nn.Name)
	}
	for _, p := range list.Items {
		if p.Status.Phase == corev1.PodRunning && podReady(p) && podStable(p, now) {
			return pass("pod %s running and ready", p.Name)
		}
	}
	return gap(25, "no pod of %s has been running and ready for %s yet", nn.Name, stableFor)
}

// stableFor is how long every container must have been up before a pod counts
// as healthy: a crash-looping pod with no readiness probe is Running+Ready for
// a moment after each restart, and that must never read as "fixed".
const stableFor = 10 * time.Second

// crashWindow is how long after a container's last termination it still
// counts as crash-looping (kubelet back-off climbs to minutes, and a slow
// OOM cycle must not read as healthy between kills).
const crashWindow = 2 * time.Minute

// podStable reports whether every container has been running for stableFor.
// A pod with no container statuses (not yet scheduled, or a bare fixture) is
// judged on its phase and Ready condition alone.
func podStable(p corev1.Pod, now time.Time) bool {
	for _, cs := range p.Status.ContainerStatuses {
		r := cs.State.Running
		if r == nil || now.Sub(r.StartedAt.Time) < stableFor {
			return false
		}
		// A slow crasher is "up" longer than stableFor between crashes; a
		// recent termination still counts against it.
		if t := cs.LastTerminationState.Terminated; t != nil && now.Sub(t.FinishedAt.Time) < crashWindow {
			return false
		}
	}
	return true
}

// stablePods counts the deployment's live, Ready, stable pods and the live
// pods found at all (0 when none are listed, e.g. a fake cluster).
func (e *Engine) stablePods(ctx context.Context, d appsv1.Deployment) (stable, total int) {
	if d.Spec.Selector == nil {
		return 0, 0
	}
	return e.stablePodsFor(ctx, d.Namespace, d.Spec.Selector.MatchLabels)
}

// stablePodsFor counts the pods matching labels in ns and how many of them
// are running, ready and have stayed up.
func (e *Engine) stablePodsFor(ctx context.Context, ns string, labels map[string]string) (stable, total int) {
	if len(labels) == 0 {
		return 0, 0
	}
	var list corev1.PodList
	if err := e.client.List(ctx, &list, client.InNamespace(ns), client.MatchingLabels(labels)); err != nil {
		return 0, 0
	}
	now := time.Now()
	for _, p := range list.Items {
		if p.DeletionTimestamp != nil {
			continue
		}
		total++
		if p.Status.Phase == corev1.PodRunning && podReady(p) && podStable(p, now) {
			stable++
		}
	}
	return stable, total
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
