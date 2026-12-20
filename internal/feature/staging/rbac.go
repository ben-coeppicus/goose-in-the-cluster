package staging

import (
	"context"

	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// applyRBAC stages the role's predefined RBAC template (FR-22/88). The cluster
// itself enforces the role; per-player identities bind to these templates.
func (s *Service) applyRBAC(ctx context.Context, roleID string, ref module.RBACRef, namespaces []string) error {
	rules := roleRules(roleID)
	if ref.Kind == "ClusterRole" {
		cr := &rbacv1.ClusterRole{
			ObjectMeta: metav1.ObjectMeta{Name: ref.Name, Labels: map[string]string{cluster.ManagedByLabel: "game"}},
			Rules:      rules,
		}
		if err := s.client.Create(ctx, cr); err != nil && !errors.IsAlreadyExists(err) {
			return err
		}
		return s.bindClusterRole(ctx, roleID, ref.Name)
	}
	for _, ns := range namespaces {
		role := &rbacv1.Role{
			ObjectMeta: metav1.ObjectMeta{Name: ref.Name, Namespace: ns, Labels: map[string]string{cluster.ManagedByLabel: "game"}},
			Rules:      rules,
		}
		if err := s.client.Create(ctx, role); err != nil && !errors.IsAlreadyExists(err) {
			return err
		}
	}
	return s.bindRoles(ctx, roleID, ref.Name, namespaces)
}

// roleRules returns the predefined permissions for a launch role. These are the
// mechanical meaning of a role (modes.md): the security goose touches RBAC, the
// developer goose cannot.
func roleRules(roleID string) []rbacv1.PolicyRule {
	readCore := rbacv1.PolicyRule{
		APIGroups: []string{""}, Resources: []string{"pods", "pods/log", "services", "events", "configmaps", "namespaces"},
		Verbs: []string{"get", "list", "watch"},
	}
	readApps := rbacv1.PolicyRule{
		APIGroups: []string{"apps"}, Resources: []string{"deployments", "statefulsets", "daemonsets", "replicasets"},
		Verbs: []string{"get", "list", "watch"},
	}
	writeApps := rbacv1.PolicyRule{
		APIGroups: []string{"apps"}, Resources: []string{"deployments", "statefulsets", "daemonsets", "replicasets"},
		Verbs: []string{"get", "list", "watch", "create", "update", "patch", "delete"},
	}
	writeCore := rbacv1.PolicyRule{
		APIGroups: []string{""}, Resources: []string{"pods", "services", "configmaps"},
		Verbs: []string{"get", "list", "watch", "create", "update", "patch", "delete"},
	}
	switch roleID {
	case "sre":
		return []rbacv1.PolicyRule{readCore, writeCore, readApps, writeApps, {
			APIGroups: []string{"batch"}, Resources: []string{"jobs", "cronjobs"},
			Verbs: []string{"get", "list", "watch", "update", "patch"},
		}}
	case "developer":
		return []rbacv1.PolicyRule{readCore, writeCore, readApps, writeApps}
	case "security":
		return []rbacv1.PolicyRule{readCore, readApps, {
			APIGroups: []string{""}, Resources: []string{"secrets", "serviceaccounts"},
			Verbs: []string{"get", "list", "watch", "create", "update", "patch", "delete"},
		}, {
			APIGroups: []string{"rbac.authorization.k8s.io"}, Resources: []string{"roles", "rolebindings", "clusterroles", "clusterrolebindings"},
			Verbs: []string{"get", "list", "watch", "create", "update", "patch", "delete"},
		}, {
			APIGroups: []string{"networking.k8s.io"}, Resources: []string{"networkpolicies"},
			Verbs: []string{"get", "list", "watch", "create", "update", "patch", "delete"},
		}}
	case "observability":
		return []rbacv1.PolicyRule{readCore, readApps, {
			APIGroups: []string{"metrics.k8s.io"}, Resources: []string{"pods", "nodes"},
			Verbs: []string{"get", "list"},
		}}
	case "network":
		return []rbacv1.PolicyRule{readCore, readApps, {
			APIGroups: []string{"networking.k8s.io"}, Resources: []string{"ingresses", "networkpolicies"},
			Verbs: []string{"get", "list", "watch", "create", "update", "patch", "delete"},
		}, {
			APIGroups: []string{""}, Resources: []string{"services", "endpoints"},
			Verbs: []string{"get", "list", "watch", "create", "update", "patch", "delete"},
		}}
	case "release":
		return []rbacv1.PolicyRule{readCore, readApps, writeApps, {
			APIGroups: []string{"batch"}, Resources: []string{"jobs", "cronjobs"},
			Verbs: []string{"get", "list", "watch", "create", "update", "patch"},
		}}
	case "lead":
		return []rbacv1.PolicyRule{readCore, readApps}
	default: // intern — a safe beginner seat
		return []rbacv1.PolicyRule{readCore, {
			APIGroups: []string{""}, Resources: []string{"pods"},
			Verbs: []string{"get", "list", "watch", "delete"},
		}}
	}
}
