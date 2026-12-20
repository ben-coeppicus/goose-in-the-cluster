package cluster

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newSvc(t *testing.T, objs ...runtime.Object) (*Service, context.Context) {
	t.Helper()
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = appsv1.AddToScheme(scheme)
	c := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(objs...).Build()
	st := testutil.NewStore(t)
	return New(c, st, testutil.NewBus(st)), context.Background()
}

func TestCollectVitals(t *testing.T) {
	replicas := int32(2)
	svc, ctx := newSvc(t,
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "n1"}, Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}},
		}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "play", Labels: map[string]string{PlayAreaLabel: "true"}}},
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: "checkout", Namespace: "play"},
			Spec:       appsv1.DeploymentSpec{Replicas: &replicas},
			Status:     appsv1.DeploymentStatus{ReadyReplicas: 2},
		},
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: "broken", Namespace: "play"},
			Spec:       appsv1.DeploymentSpec{Replicas: &replicas},
			Status:     appsv1.DeploymentStatus{ReadyReplicas: 0},
		},
	)
	v, err := svc.Collect(ctx)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if len(v.Nodes) != 1 || len(v.Workloads) != 2 {
		t.Fatalf("vitals: %d nodes %d workloads", len(v.Nodes), len(v.Workloads))
	}
	if v.Overall != api.VitalsHealthCritical {
		t.Fatalf("overall should be critical (broken deployment), got %s", v.Overall)
	}
	// Cached read returns the same without re-collecting.
	v2, err := svc.Vitals(ctx)
	if err != nil || v2.Overall != v.Overall {
		t.Fatalf("cached vitals: %v", err)
	}
}

func TestInventoryAndReadiness(t *testing.T) {
	svc, ctx := newSvc(t,
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "n1"}, Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}},
		}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "play", Labels: map[string]string{PlayAreaLabel: "true"}}},
		&corev1.Pod{ObjectMeta: metav1.ObjectMeta{
			Name: "p1", Namespace: "play", Labels: map[string]string{ManagedByLabel: "game"},
		}},
	)
	inv, err := svc.Inventory(ctx)
	if err != nil || len(inv) != 1 {
		t.Fatalf("inventory: %v len=%d", err, len(inv))
	}
	if inv[0].ManagedBy != api.InventoryItemManagedByGame {
		t.Fatalf("managedBy: %s", inv[0].ManagedBy)
	}
	rep, err := svc.Readiness(ctx)
	if err != nil || !rep.Ready {
		t.Fatalf("readiness: %v %+v", err, rep)
	}
}
