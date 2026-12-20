package verifier

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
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
		return e.resourceLimitsSet(ctx, nn)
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
		return gap(0, "deployment %s not found", nn.Name)
	}
	desired := int32(1)
	if d.Spec.Replicas != nil {
		desired = *d.Spec.Replicas
	}
	if desired == 0 {
		return pass("deployment %s scaled to 0 (suspended)", nn.Name)
	}
	if d.Status.ReadyReplicas >= desired {
		return pass("deployment %s healthy (%d/%d ready)", nn.Name, d.Status.ReadyReplicas, desired)
	}
	return gap(float64(d.Status.ReadyReplicas)/float64(desired)*100,
		"deployment %s has %d/%d replicas ready", nn.Name, d.Status.ReadyReplicas, desired)
}

func (e *Engine) secretRotated(ctx context.Context, nn types.NamespacedName) Outcome {
	var s corev1.Secret
	if err := e.client.Get(ctx, nn, &s); err != nil {
		return gap(0, "secret %s not found", nn.Name)
	}
	if s.Annotations["goose.dev/leaked"] == "true" {
		return gap(0, "secret %s is still the leaked credential", nn.Name)
	}
	if s.Annotations["goose.dev/rotated"] == "true" {
		return pass("secret %s rotated", nn.Name)
	}
	return gap(0, "secret %s has not been rotated", nn.Name)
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

func (e *Engine) resourceLimitsSet(ctx context.Context, nn types.NamespacedName) Outcome {
	var d appsv1.Deployment
	if err := e.client.Get(ctx, nn, &d); err != nil {
		return gap(0, "deployment %s not found", nn.Name)
	}
	for _, c := range d.Spec.Template.Spec.Containers {
		if c.Resources.Limits.Memory().IsZero() || c.Resources.Limits.Cpu().IsZero() {
			return gap(50, "container %s in %s lacks cpu/memory limits", c.Name, nn.Name)
		}
	}
	return pass("deployment %s has resource limits", nn.Name)
}

// podRunning passes when the named pod — or, since Deployment pods have
// generated names, any pod labelled app=<name> — is Running and Ready.
func (e *Engine) podRunning(ctx context.Context, nn types.NamespacedName) Outcome {
	var pod corev1.Pod
	if err := e.client.Get(ctx, nn, &pod); err == nil {
		if pod.Status.Phase == corev1.PodRunning && podReady(pod) {
			return pass("pod %s running and ready", nn.Name)
		}
		return gap(25, "pod %s is not running and ready", nn.Name)
	}
	var list corev1.PodList
	if err := e.client.List(ctx, &list, client.InNamespace(nn.Namespace), client.MatchingLabels{"app": nn.Name}); err != nil || len(list.Items) == 0 {
		return gap(0, "pod %s not found", nn.Name)
	}
	for _, p := range list.Items {
		if p.Status.Phase == corev1.PodRunning && podReady(p) {
			return pass("pod %s running and ready", p.Name)
		}
	}
	return gap(25, "no pod of %s is running and ready yet", nn.Name)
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
