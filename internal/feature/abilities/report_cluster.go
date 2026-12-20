package abilities

import (
	"context"
	"fmt"
	"sort"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// needCluster guards the forensics reports that read the live cluster.
func (s *Service) needCluster() error {
	if s.client == nil {
		return apperr.Conflict(apperr.CodeConflict, "the cluster is not reachable for forensics right now")
	}
	return nil
}

// reportRBAC audits Roles and bindings in the table's namespaces, flagging
// wildcard grants and subjects bound to powerful roles (security goose).
func reportRBAC(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := s.needCluster(); err != nil {
		return err
	}
	var lines, flagged []string
	for _, ns := range s.namespaces(ctx, a) {
		var roles rbacv1.RoleList
		if err := s.client.List(ctx, &roles, client.InNamespace(ns)); err != nil {
			continue
		}
		for _, r := range roles.Items {
			wild := wildcardRules(r.Rules)
			lines = append(lines, fmt.Sprintf("- Role `%s/%s`: %d rule(s)%s", ns, r.Name, len(r.Rules), map[bool]string{true: " **wildcard**"}[wild]))
			if wild {
				flagged = append(flagged, ns+"/"+r.Name)
			}
		}
		var bindings rbacv1.RoleBindingList
		if err := s.client.List(ctx, &bindings, client.InNamespace(ns)); err == nil {
			for _, b := range bindings.Items {
				lines = append(lines, fmt.Sprintf("- Binding `%s/%s` -> role `%s` (%d subject(s))", ns, b.Name, b.RoleRef.Name, len(b.Subjects)))
			}
		}
	}
	sort.Strings(flagged)
	setReport(res, "RBAC Audit", join("Roles and bindings in your namespaces:", lines)+
		fmt.Sprintf("\n\nOver-permissive roles: %d.", len(flagged)), map[string]any{"overPermissive": flagged})
	return nil
}

func wildcardRules(rules []rbacv1.PolicyRule) bool {
	for _, r := range rules {
		for _, set := range [][]string{r.Verbs, r.Resources, r.APIGroups} {
			for _, v := range set {
				if v == "*" {
					return true
				}
			}
		}
	}
	return false
}

// reportTraffic maps Services to the pods behind them, highlighting selectors
// that match no pods (network goose).
func reportTraffic(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := s.needCluster(); err != nil {
		return err
	}
	lines, orphans := []string{}, []string{}
	for _, ns := range s.namespaces(ctx, a) {
		var svcs corev1.ServiceList
		if err := s.client.List(ctx, &svcs, client.InNamespace(ns)); err != nil {
			continue
		}
		for _, svc := range svcs.Items {
			n := -1
			if len(svc.Spec.Selector) > 0 {
				var pods corev1.PodList
				if err := s.client.List(ctx, &pods, client.InNamespace(ns), client.MatchingLabels(svc.Spec.Selector)); err == nil {
					n = len(pods.Items)
				}
			}
			switch {
			case n == 0:
				orphans = append(orphans, ns+"/"+svc.Name)
				lines = append(lines, fmt.Sprintf("- `%s/%s` -> **no matching pods** (selector %v)", ns, svc.Name, svc.Spec.Selector))
			case n > 0:
				lines = append(lines, fmt.Sprintf("- `%s/%s` -> %d pod(s)", ns, svc.Name, n))
			default:
				lines = append(lines, fmt.Sprintf("- `%s/%s` (no selector)", ns, svc.Name))
			}
		}
	}
	sort.Strings(orphans)
	setReport(res, "Traffic Map", join("Services and what answers behind them:", lines), map[string]any{"selectorsWithNoPods": orphans})
	return nil
}

// reportTrace follows request paths Ingress -> Service -> pods (observability goose).
func reportTrace(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := s.needCluster(); err != nil {
		return err
	}
	var lines []string
	for _, ns := range s.namespaces(ctx, a) {
		var ings networkingv1.IngressList
		if err := s.client.List(ctx, &ings, client.InNamespace(ns)); err != nil {
			continue
		}
		for _, ing := range ings.Items {
			for _, rule := range ing.Spec.Rules {
				if rule.HTTP == nil {
					continue
				}
				for _, p := range rule.HTTP.Paths {
					if p.Backend.Service == nil {
						continue
					}
					lines = append(lines, fmt.Sprintf("- %s%s -> service `%s/%s` :%d",
						rule.Host, p.Path, ns, p.Backend.Service.Name, p.Backend.Service.Port.Number))
				}
			}
		}
	}
	if len(lines) == 0 {
		lines = append(lines, "- no ingress paths found in your namespaces; start from the service that should be exposed")
	}
	setReport(res, "Trace Request", join("Request paths into your services:", lines), nil)
	return nil
}

// reportPipeline reads rollout history: each Deployment's revisions and images
// (release goose).
func reportPipeline(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := s.needCluster(); err != nil {
		return err
	}
	var lines []string
	for _, ns := range s.namespaces(ctx, a) {
		var deps appsv1.DeploymentList
		if err := s.client.List(ctx, &deps, client.InNamespace(ns)); err != nil {
			continue
		}
		for _, d := range deps.Items {
			images := []string{}
			for _, c := range d.Spec.Template.Spec.Containers {
				images = append(images, c.Image)
			}
			lines = append(lines, fmt.Sprintf("- `%s/%s`: revision %s, %d/%d ready, image %s",
				ns, d.Name, d.Annotations["deployment.kubernetes.io/revision"], d.Status.ReadyReplicas,
				ptrInt(d.Spec.Replicas), strings.Join(images, ", ")))
		}
	}
	setReport(res, "Pipeline Report", join("Releases live in your namespaces:", lines), nil)
	return nil
}

func ptrInt(p *int32) int32 {
	if p == nil {
		return 1
	}
	return *p
}

func join(head string, lines []string) string {
	if len(lines) == 0 {
		return head + "\n\n- nothing found"
	}
	return head + "\n\n" + strings.Join(lines, "\n")
}
