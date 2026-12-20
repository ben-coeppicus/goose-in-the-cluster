//go:build e2e_cluster

package cluster

import (
	"context"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func isolationPolicy(name string) *networkingv1.NetworkPolicy {
	return &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "stganders"},
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: metav1.LabelSelector{MatchLabels: map[string]string{"app": "records-service"}},
			PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress},
			Ingress: []networkingv1.NetworkPolicyIngressRule{{
				From: []networkingv1.NetworkPolicyPeer{{PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "privacy-audit"}}}},
			}},
		},
	}
}

// The Audit: a leaked credential and an over-permissive role. The player
// contains, rotates, tightens, segments and passes the composite audit.
func TestTheAudit(t *testing.T) {
	g := start(t, "the-audit", "stganders", "stganders-records")
	ctx := context.Background()

	eventually(t, 3*time.Minute, "records-service 2/2 and privacy-audit ready", func() string {
		for name, want := range map[string]int32{"records-service": 2, "privacy-audit": 1} {
			var d appsv1.Deployment
			if err := g.k.Get(ctx, client.ObjectKey{Namespace: "stganders", Name: name}, &d); err != nil {
				return err.Error()
			}
			if d.Status.ReadyReplicas < want {
				return name + " not ready"
			}
		}
		return ""
	})

	// The goose strikes: the secret leaks and the role is opened wide.
	for _, inc := range []string{"leak-the-db-secret", "overpermissive-role"} {
		if err := g.o.Chaos.FireManual(ctx, g.runID, inc, ""); err != nil {
			t.Fatalf("fire %s: %v", inc, err)
		}
	}
	g.assertNotVerified("contain-breach", "rotate-secret", "fix-rbac", "segment-access", "pass-audit")

	// Contain + segment: two NetworkPolicies.
	for _, name := range []string{"records-isolation", "records-segmentation"} {
		if err := g.k.Create(ctx, isolationPolicy(name)); err != nil {
			t.Fatal(err)
		}
	}

	// Rotate: change the credential's data (what a player does with kubectl).
	var sec corev1.Secret
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "stganders", Name: "records-db"}, &sec); err != nil {
		t.Fatal(err)
	}
	sec.Data = map[string][]byte{"DB_USER": []byte("records"), "DB_PASSWORD": []byte("rK9v-2mXq-Zt7L-pW4e-Nb1Y")}
	if err := g.k.Update(ctx, &sec); err != nil {
		t.Fatal(err)
	}

	// Tighten the role: no wildcards.
	var role rbacv1.Role
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "stganders", Name: "records-admin"}, &role); err != nil {
		t.Fatal(err)
	}
	role.Rules = []rbacv1.PolicyRule{{APIGroups: []string{""}, Resources: []string{"configmaps"}, Verbs: []string{"get", "list"}}}
	if err := g.k.Update(ctx, &role); err != nil {
		t.Fatal(err)
	}

	// Enforce a Pod Security Standard on the namespace.
	var ns corev1.Namespace
	if err := g.k.Get(ctx, client.ObjectKey{Name: "stganders"}, &ns); err != nil {
		t.Fatal(err)
	}
	if ns.Labels == nil {
		ns.Labels = map[string]string{}
	}
	ns.Labels["pod-security.kubernetes.io/enforce"] = "baseline"
	if err := g.k.Update(ctx, &ns); err != nil {
		t.Fatal(err)
	}

	g.verify(time.Minute, "contain-breach", "rotate-secret", "fix-rbac", "segment-access", "pass-audit")
}
