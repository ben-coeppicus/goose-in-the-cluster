package staging

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/access"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// A role-only clue is a Secret that exactly one role's group may get, by name.
func TestRoleCluesStageAsPerRoleScopedSecret(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = rbacv1.AddToScheme(scheme)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	s := &Service{client: c}
	ctx := context.Background()
	m := module.Module{Staging: module.Staging{
		Namespaces: []string{"play"},
		RoleClues:  []module.RoleClue{{ID: "trace-hint", Role: "observability", Namespace: "play", Data: map[string]string{"hint": "look at the sidecar"}}},
	}}
	if err := s.applyModule(ctx, m, []string{"play"}, Options{}); err != nil {
		t.Fatal(err)
	}
	var secret corev1.Secret
	if err := c.Get(ctx, types.NamespacedName{Namespace: "play", Name: "trace-hint"}, &secret); err != nil || string(secret.Data["hint"]) != "look at the sidecar" {
		t.Fatalf("clue secret missing: %v %+v", err, secret)
	}
	var role rbacv1.Role
	if err := c.Get(ctx, types.NamespacedName{Namespace: "play", Name: "goose-clue-trace-hint"}, &role); err != nil {
		t.Fatal(err)
	}
	r := role.Rules[0]
	if len(r.ResourceNames) != 1 || r.ResourceNames[0] != "trace-hint" || len(r.Verbs) != 1 || r.Verbs[0] != "get" || r.Resources[0] != "secrets" {
		t.Fatalf("role must grant get on just the clue: %+v", r)
	}
	var rb rbacv1.RoleBinding
	if err := c.Get(ctx, types.NamespacedName{Namespace: "play", Name: "goose-clue-trace-hint"}, &rb); err != nil {
		t.Fatal(err)
	}
	if len(rb.Subjects) != 1 || rb.Subjects[0].Name != access.RoleGroup("observability") {
		t.Fatalf("clue must bind only the observability group: %+v", rb.Subjects)
	}
	// Idempotent re-staging.
	if err := s.applyModule(ctx, m, []string{"play"}, Options{}); err != nil {
		t.Fatalf("re-apply: %v", err)
	}
	// And the generic role templates are untouched: the observability template still has no secrets access.
	for _, rule := range roleRules("observability") {
		for _, res := range rule.Resources {
			if res == "secrets" {
				t.Fatal("generic observability template must not read secrets")
			}
		}
	}
}
