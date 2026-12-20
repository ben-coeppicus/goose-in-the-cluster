package chaos

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
)

func playNS(name string, play bool) *corev1.Namespace {
	l := map[string]string{}
	if play {
		l[playAreaLabel] = "true"
	}
	return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: l}}
}

func plantedPack() pkgchaos.Pack {
	return pkgchaos.Pack{Slug: "p", Incidents: []pkgchaos.Incident{
		{ID: "lie", Layer: "misinformation", Cost: 5, Title: "Lie", Effect: pkgchaos.Effect{Kind: "falseLog",
			Params: map[string]string{"namespace": "play", "name": "web", "message": "ERROR: all is lost"}}},
		{ID: "dns", Layer: "infrastructure", Cost: 5, Title: "DNS", Effect: pkgchaos.Effect{Kind: "dnsTrouble",
			Params: map[string]string{"namespace": "play", "name": "web"}}},
		{ID: "outside", Layer: "misinformation", Cost: 5, Title: "Out", Effect: pkgchaos.Effect{Kind: "falseLog",
			Params: map[string]string{"namespace": "kube-system", "name": "x", "message": "no"}}},
	}}
}

func TestFalseLogPlantsLabelledConfigMapAndContainUndoesIt(t *testing.T) {
	e, st, _, runID := newEngine(t)
	ctx := context.Background()
	c := fake.NewClientBuilder().WithObjects(playNS("play", true), playNS("kube-system", false)).Build()
	e.client = c
	e.packs = func(context.Context, string) (pkgchaos.Pack, error) { return plantedPack(), nil }
	if err := e.FireManual(ctx, runID, "lie", ""); err != nil {
		t.Fatal(err)
	}
	var cm corev1.ConfigMap
	key := types.NamespacedName{Namespace: "play", Name: plantedName("goose-log", "lie")}
	if err := c.Get(ctx, key, &cm); err != nil {
		t.Fatalf("false log not planted: %v", err)
	}
	if cm.Labels[managedByLabel] != "goose" || cm.Annotations[incidentAnnot] != "lie" || cm.Data["log"] != "ERROR: all is lost" {
		t.Fatalf("planted artifact wrong: %+v", cm)
	}
	alerts, _ := st.Q.ListChaosAlerts(ctx, runID)
	if len(alerts) != 1 {
		t.Fatalf("alerts = %d", len(alerts))
	}
	if err := e.ContainAlert(ctx, alerts[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, key, &cm); !errors.IsNotFound(err) {
		t.Fatalf("containing the incident should remove the false log, err=%v", err)
	}
}

func TestDNSTroubleAppliesReversiblePolicyAndCleanupRemovesIt(t *testing.T) {
	e, _, _, runID := newEngine(t)
	ctx := context.Background()
	c := fake.NewClientBuilder().WithObjects(playNS("play", true)).Build()
	e.client = c
	e.packs = func(context.Context, string) (pkgchaos.Pack, error) { return plantedPack(), nil }
	if err := e.FireManual(ctx, runID, "dns", ""); err != nil {
		t.Fatal(err)
	}
	var np networkingv1.NetworkPolicy
	key := types.NamespacedName{Namespace: "play", Name: plantedName("goose-dns", "dns")}
	if err := c.Get(ctx, key, &np); err != nil {
		t.Fatalf("dns policy not applied: %v", err)
	}
	if np.Labels[managedByLabel] != "goose" || np.Spec.PodSelector.MatchLabels["app"] != "web" {
		t.Fatalf("policy wrong: %+v", np)
	}
	for _, p := range np.Spec.Egress[0].Ports {
		if int(p.Port.IntVal) <= 53 && p.EndPort != nil && int(*p.EndPort) >= 53 {
			t.Fatalf("port 53 must stay blocked: %+v", p)
		}
	}
	if err := e.Cleanup(ctx, runID); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, key, &np); !errors.IsNotFound(err) {
		t.Fatalf("cleanup should remove the policy, err=%v", err)
	}
}

func TestPlantedEffectsRefuseNonPlayAreaNamespaces(t *testing.T) {
	e, _, _, runID := newEngine(t)
	ctx := context.Background()
	c := fake.NewClientBuilder().WithObjects(playNS("kube-system", false)).Build()
	e.client = c
	e.packs = func(context.Context, string) (pkgchaos.Pack, error) { return plantedPack(), nil }
	if err := e.FireManual(ctx, runID, "outside", ""); err == nil {
		t.Fatal("must refuse a namespace outside the play area")
	}
	var list corev1.ConfigMapList
	_ = c.List(ctx, &list)
	if len(list.Items) != 0 {
		t.Fatalf("nothing may be created outside the play area: %d", len(list.Items))
	}
}

func TestRoleScopedFalseLogIsAClueOnlyThatRoleCanRead(t *testing.T) {
	e, st, _, runID := newEngine(t)
	ctx := context.Background()
	c := fake.NewClientBuilder().WithObjects(playNS("play", true)).Build()
	e.client = c
	pack := pkgchaos.Pack{Slug: "p", Incidents: []pkgchaos.Incident{{ID: "whisper-log", Layer: "misinformation", Cost: 5, Title: "W",
		Effect: pkgchaos.Effect{Kind: "falseLog", Params: map[string]string{"namespace": "play", "name": "web", "message": "psst", "role": "observability"}}}}}
	e.packs = func(context.Context, string) (pkgchaos.Pack, error) { return pack, nil }
	if err := e.FireManual(ctx, runID, "whisper-log", ""); err != nil {
		t.Fatal(err)
	}
	var role rbacv1.Role
	if err := c.Get(ctx, types.NamespacedName{Namespace: "play", Name: "goose-clue-" + plantedName("goose-log", "whisper-log")}, &role); err != nil {
		t.Fatalf("role-only clue needs its scoping Role: %v", err)
	}
	var cm corev1.ConfigMap
	if err := c.Get(ctx, types.NamespacedName{Namespace: "play", Name: plantedName("goose-log", "whisper-log")}, &cm); !errors.IsNotFound(err) {
		t.Fatal("a role-only clue must not be a ConfigMap every role can read")
	}
	if err := e.Cleanup(ctx, runID); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, client.ObjectKeyFromObject(&role), &role); !errors.IsNotFound(err) {
		t.Fatalf("cleanup should remove the clue RBAC: %v", err)
	}
	_ = st
}
