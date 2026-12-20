package access

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// RoleClue is a clue only one role can read from the cluster (FR-69): the
// text lives in a Secret in a play-area namespace, and a dedicated Role grants
// `get` on exactly that Secret (resourceNames) to the role's group.
//
// A Secret rather than a ConfigMap is deliberate: the generic role templates
// grant every role read access to ConfigMaps, so a ConfigMap could never be
// exclusive, while Secrets are granted only to the security role (which reads
// secrets by design) — the generic templates stay unchanged.
type RoleClue struct {
	// Name is the Secret's (and the Role/RoleBinding suffix) name.
	Name string
	// Namespace is the play-area namespace holding the clue.
	Namespace string
	// RoleID is the launch role that may read it.
	RoleID string
	// Data is the clue content.
	Data map[string]string
	// ManagedBy is the goose.dev/managed-by value ("game" for staged clues,
	// "goose" for clues planted by the chaos engine).
	ManagedBy string
	// Annotations are copied onto the Secret (e.g. the incident id).
	Annotations map[string]string
}

const (
	managedByLabel = "goose.dev/managed-by"
	clueRolePrefix = "goose-clue-"
)

func (c RoleClue) meta(name string) metav1.ObjectMeta {
	by := c.ManagedBy
	if by == "" {
		by = "game"
	}
	return metav1.ObjectMeta{
		Name: name, Namespace: c.Namespace,
		Labels: map[string]string{managedByLabel: by, "goose.dev/clue-role": c.RoleID},
	}
}

// Objects builds the clue Secret and the Role/RoleBinding that scope it.
func (c RoleClue) Objects() (*corev1.Secret, *rbacv1.Role, *rbacv1.RoleBinding) {
	data := map[string][]byte{}
	for k, v := range c.Data {
		data[k] = []byte(v)
	}
	secret := &corev1.Secret{ObjectMeta: c.meta(c.Name), Type: corev1.SecretTypeOpaque, Data: data}
	secret.Annotations = c.Annotations
	role := &rbacv1.Role{
		ObjectMeta: c.meta(clueRolePrefix + c.Name),
		Rules: []rbacv1.PolicyRule{{
			APIGroups: []string{""}, Resources: []string{"secrets"},
			ResourceNames: []string{c.Name}, Verbs: []string{"get"},
		}},
	}
	binding := &rbacv1.RoleBinding{
		ObjectMeta: c.meta(clueRolePrefix + c.Name),
		Subjects:   []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: RoleGroup(c.RoleID)}},
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: clueRolePrefix + c.Name},
	}
	return secret, role, binding
}

// ApplyRoleClue idempotently creates the clue and its RBAC.
func ApplyRoleClue(ctx context.Context, c client.Client, clue RoleClue) error {
	secret, role, binding := clue.Objects()
	for _, obj := range []client.Object{secret, role, binding} {
		if err := c.Create(ctx, obj); err != nil && !errors.IsAlreadyExists(err) {
			return err
		}
	}
	return nil
}

// RemoveRoleClue deletes the clue and its RBAC; missing objects are fine.
func RemoveRoleClue(ctx context.Context, c client.Client, clue RoleClue) error {
	secret, role, binding := clue.Objects()
	for _, obj := range []client.Object{binding, role, secret} {
		if err := c.Delete(ctx, obj); err != nil && !errors.IsNotFound(err) {
			return err
		}
	}
	return nil
}
