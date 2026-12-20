package tidy

import (
	"bytes"
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func pod(app, name string) *corev1.Pod {
	return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "honkart", Labels: map[string]string{"app": app}}}
}

func remaining(t *testing.T, cs *fake.Clientset, app string) int {
	t.Helper()
	l, err := cs.CoreV1().Pods("honkart").List(context.Background(), metav1.ListOptions{LabelSelector: "app=" + app})
	if err != nil {
		t.Fatal(err)
	}
	return len(l.Items)
}

func TestTidyGentleDeletesNothing(t *testing.T) {
	cs := fake.NewSimpleClientset(pod("checkout", "c1"), pod("checkout", "c2"))
	var out bytes.Buffer
	if code := Run(context.Background(), []string{"--target=checkout", "--mode=gentle"}, cs, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if n := remaining(t, cs, "checkout"); n != 2 {
		t.Fatalf("gentle mode removed pods: %d left", n)
	}
}

func TestTidyAggressiveDeletesTargetPodsOnly(t *testing.T) {
	cs := fake.NewSimpleClientset(pod("checkout", "c1"), pod("checkout", "c2"), pod("checkout", "c3"), pod("storefront", "s1"))
	var out bytes.Buffer
	if code := Run(context.Background(), []string{"--target=checkout", "--mode=aggressive"}, cs, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if n := remaining(t, cs, "checkout"); n != 0 {
		t.Fatalf("%d checkout pods left", n)
	}
	if n := remaining(t, cs, "storefront"); n != 1 {
		t.Fatalf("storefront pod must survive, %d left", n)
	}
}

func TestTidyForbiddenExitsOneAndLogsWhy(t *testing.T) {
	cs := fake.NewSimpleClientset(pod("checkout", "c1"))
	cs.PrependReactor("*", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "pods"}, "", nil)
	})
	var out bytes.Buffer
	if code := Run(context.Background(), []string{"--target=checkout", "--mode=aggressive"}, cs, &out); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !bytes.Contains(out.Bytes(), []byte("forbidden")) {
		t.Fatalf("log should say forbidden, got %s", out.String())
	}
}

func TestTidyFallsBackToEnvForModeAndTarget(t *testing.T) {
	t.Setenv("TIDY_MODE", "aggressive")
	t.Setenv("TIDY_TARGET", "checkout")
	cs := fake.NewSimpleClientset(pod("checkout", "c1"))
	var out bytes.Buffer
	if code := Run(context.Background(), nil, cs, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if n := remaining(t, cs, "checkout"); n != 0 {
		t.Fatalf("env config ignored, %d left", n)
	}
}
