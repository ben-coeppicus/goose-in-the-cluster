package staging

import (
	"context"

	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/access"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
)

// subjectFor is the group every player of a role authenticates into (the
// certificate's O), so binding the group grants the role's RBAC (FR-22/88).
func subjectFor(roleID string) []rbacv1.Subject {
	return []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: access.RoleGroup(roleID)}}
}

func bindingLabels() map[string]string { return map[string]string{cluster.ManagedByLabel: "game"} }

// bindRoles idempotently binds the role group to the namespaced Role in each
// play namespace.
func (s *Service) bindRoles(ctx context.Context, roleID, roleName string, namespaces []string) error {
	for _, ns := range namespaces {
		rb := &rbacv1.RoleBinding{
			ObjectMeta: metav1.ObjectMeta{Name: bindingName(roleID, roleName), Namespace: ns, Labels: bindingLabels()},
			Subjects:   subjectFor(roleID),
			RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: roleName},
		}
		if err := s.client.Create(ctx, rb); err != nil && !errors.IsAlreadyExists(err) {
			return err
		}
	}
	return nil
}

// bindClusterRole idempotently binds the role group to a ClusterRole.
func (s *Service) bindClusterRole(ctx context.Context, roleID, roleName string) error {
	crb := &rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{Name: bindingName(roleID, roleName), Labels: bindingLabels()},
		Subjects:   subjectFor(roleID),
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: roleName},
	}
	if err := s.client.Create(ctx, crb); err != nil && !errors.IsAlreadyExists(err) {
		return err
	}
	return nil
}

func bindingName(roleID, roleName string) string { return "goose-" + roleID + "-" + roleName }
