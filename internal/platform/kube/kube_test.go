package kube

import (
	"context"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	fakeclient "sigs.k8s.io/controller-runtime/pkg/client/fake"
)

const manifest = `
apiVersion: apps/v1
kind: Deployment
metadata: {name: web, namespace: demo}
spec:
  replicas: 1
  selector: {matchLabels: {app: web}}
  template:
    metadata: {labels: {app: web}}
    spec: {containers: [{name: web, image: nginx}]}
---
apiVersion: v1
kind: Namespace
metadata: {name: demo}
---
`

func newFake() client.Client {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	return fakeclient.NewClientBuilder().WithScheme(s).Build()
}

func TestParseYAMLOrdersNamespaceFirst(t *testing.T) {
	objs, err := ParseYAML([]byte(manifest))
	if err != nil {
		t.Fatal(err)
	}
	if len(objs) != 2 || objs[0].GetKind() != "Namespace" || objs[1].GetKind() != "Deployment" {
		t.Fatalf("unexpected order: %v", objs)
	}
	if _, err := ParseYAML([]byte("kind: Foo\n")); err == nil {
		t.Fatal("expected error for object without name")
	}
}

func TestApplyDryRunThenApplyThenDelete(t *testing.T) {
	c := newFake()
	ctx := context.Background()

	dry, err := ApplyYAML(ctx, c, []byte(manifest), ApplyOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(dry) != 2 || dry[0].Action != ActionCreate {
		t.Fatalf("dry-run result: %+v", dry)
	}
	var ns corev1.Namespace
	if err := c.Get(ctx, client.ObjectKey{Name: "demo"}, &ns); err == nil {
		t.Fatal("dry-run must not persist")
	}

	if _, err := ApplyYAML(ctx, c, []byte(manifest), ApplyOptions{}); err != nil {
		t.Fatal(err)
	}
	var d appsv1.Deployment
	if err := c.Get(ctx, client.ObjectKey{Namespace: "demo", Name: "web"}, &d); err != nil {
		t.Fatal(err)
	}
	again, err := ApplyYAML(ctx, c, []byte(manifest), ApplyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if again[0].Action == ActionCreate {
		t.Fatalf("second apply should not create: %+v", again)
	}

	del, err := DeleteYAML(ctx, c, []byte(manifest))
	if err != nil || del[0].Kind != "Deployment" || del[1].Kind != "Namespace" {
		t.Fatalf("delete order/err: %+v %v", del, err)
	}
	if _, err := DeleteYAML(ctx, c, []byte(manifest)); err != nil {
		t.Fatalf("delete of missing objects must be ignored: %v", err)
	}
}

func TestWaitDeploymentReady(t *testing.T) {
	one := int32(1)
	d := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "op", Namespace: "ns", Generation: 1},
		Spec:       appsv1.DeploymentSpec{Replicas: &one},
		Status:     appsv1.DeploymentStatus{ObservedGeneration: 1, Replicas: 1, UpdatedReplicas: 1, AvailableReplicas: 1},
	}
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	c := fakeclient.NewClientBuilder().WithScheme(s).WithObjects(d).Build()
	if err := WaitDeploymentReady(context.Background(), c, "ns", "op", 3*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := WaitDeploymentReady(context.Background(), c, "ns", "missing", 1500*time.Millisecond); err == nil {
		t.Fatal("expected timeout")
	}
}

func TestResolvePodFromService(t *testing.T) {
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: "op", Namespace: "ns"},
		Spec:       corev1.ServiceSpec{Selector: map[string]string{"app": "op"}},
	}
	notReady := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "ns", Labels: map[string]string{"app": "op"}},
		Status: corev1.PodStatus{Phase: corev1.PodRunning}}
	ready := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "b", Namespace: "ns", Labels: map[string]string{"app": "op"}},
		Status: corev1.PodStatus{Phase: corev1.PodRunning, Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}}}
	cs := fake.NewSimpleClientset(svc, notReady, ready)
	got, err := ResolvePod(context.Background(), cs, "ns", "service/op")
	if err != nil || got != "b" {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, _ := ResolvePod(context.Background(), cs, "ns", "pod/x"); got != "x" {
		t.Fatalf("pod target: %q", got)
	}
	if _, err := ResolvePod(context.Background(), cs, "ns", "job/x"); err == nil {
		t.Fatal("expected unsupported target error")
	}
}
