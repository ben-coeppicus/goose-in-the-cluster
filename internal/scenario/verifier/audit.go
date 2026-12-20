package verifier

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
)

// podSecurityEnforceLabel is the namespace label that enforces a Pod Security
// Standard.
const podSecurityEnforceLabel = "pod-security.kubernetes.io/enforce"

// securityAudit computes "the audit" from the cluster's real security posture
// (modules.md, The Audit). It is a composite of independent findings, each read
// from live state, never from effort or declarations:
//
//	secret      — the leaked credential was rotated
//	role        — the over-permissive Role has no wildcard rules
//	policies    — comma-separated NetworkPolicies exist (segmentation)
//	pss         — namespace enforces a Pod Security Standard (baseline|restricted)
//	workloads   — comma-separated Deployments run non-root and unprivileged
//
// namespace scopes every namespaced finding. Progress is the share of findings
// that pass; the audit is passed only when none have gaps, so an audit that
// finds gaps is partial success and names each gap.
func (e *Engine) securityAudit(ctx context.Context, p map[string]string) Outcome {
	ns := p["namespace"]
	var findings []Outcome
	if n := p["secret"]; n != "" {
		findings = append(findings, e.secretRotated(ctx, types.NamespacedName{Namespace: ns, Name: n}))
	}
	if n := p["role"]; n != "" {
		findings = append(findings, e.rbacTightened(ctx, types.NamespacedName{Namespace: ns, Name: n}))
	}
	for _, n := range splitList(p["policies"]) {
		findings = append(findings, e.evaluateNamedPolicy(ctx, ns, n))
	}
	if level := p["pss"]; level != "" {
		findings = append(findings, e.podSecurity(ctx, ns, level))
	}
	for _, n := range splitList(p["workloads"]) {
		findings = append(findings, e.workloadHardened(ctx, types.NamespacedName{Namespace: ns, Name: n}))
	}
	if len(findings) == 0 {
		return gap(0, "audit has nothing to inspect")
	}
	out := Outcome{}
	passed := 0
	for _, f := range findings {
		out.Evidence = append(out.Evidence, f.Evidence...)
		out.Gaps = append(out.Gaps, f.Gaps...)
		if f.Verified {
			passed++
		}
	}
	out.Progress = float64(passed) / float64(len(findings)) * 100
	out.Verified = passed == len(findings)
	if out.Verified {
		out.Evidence = append(out.Evidence, fmt.Sprintf("audit passed: %d/%d findings clean", passed, len(findings)))
	}
	return out
}

func (e *Engine) evaluateNamedPolicy(ctx context.Context, ns, name string) Outcome {
	return e.evaluateKind(ctx, "networkPolicyExists", ns, name)
}

// podSecurity checks the namespace enforces at least the requested standard.
func (e *Engine) podSecurity(ctx context.Context, ns, want string) Outcome {
	var n corev1.Namespace
	if err := e.client.Get(ctx, types.NamespacedName{Name: ns}, &n); err != nil {
		return gap(0, "namespace %s not found", ns)
	}
	got := n.Labels[podSecurityEnforceLabel]
	rank := map[string]int{"": 0, "privileged": 0, "baseline": 1, "restricted": 2}
	if rank[got] >= rank[want] && rank[want] > 0 {
		return pass("namespace %s enforces pod-security %q", ns, got)
	}
	return gap(0, "namespace %s does not enforce pod-security %q (found %q)", ns, want, got)
}

// workloadHardened checks every container runs non-root and unprivileged.
func (e *Engine) workloadHardened(ctx context.Context, nn types.NamespacedName) Outcome {
	var d appsv1.Deployment
	if err := e.client.Get(ctx, nn, &d); err != nil {
		return gap(0, "deployment %s not found", nn.Name)
	}
	podNonRoot := d.Spec.Template.Spec.SecurityContext != nil &&
		d.Spec.Template.Spec.SecurityContext.RunAsNonRoot != nil &&
		*d.Spec.Template.Spec.SecurityContext.RunAsNonRoot
	for _, c := range d.Spec.Template.Spec.Containers {
		sc := c.SecurityContext
		if sc != nil && sc.Privileged != nil && *sc.Privileged {
			return gap(0, "container %s in %s is privileged", c.Name, nn.Name)
		}
		nonRoot := podNonRoot
		if sc != nil && sc.RunAsNonRoot != nil {
			nonRoot = *sc.RunAsNonRoot
		}
		if !nonRoot {
			return gap(0, "container %s in %s may run as root", c.Name, nn.Name)
		}
	}
	return pass("deployment %s runs non-root and unprivileged", nn.Name)
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
