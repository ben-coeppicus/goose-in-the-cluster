package deploy

import (
	"context"
	"errors"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func ptr(b bool) *bool { return &b }

func newSvc(t *testing.T, objs ...client.Object) (*Service, client.Client) {
	t.Helper()
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).Build()
	svc := New(func() (string, error) { return "generated-key", nil }).
		WithClients(func(Target) (client.Client, *rest.Config, error) { return c, &rest.Config{}, nil })
	return svc, c
}

// readyDeployment simulates the rollout controller, which the fake lacks.
func readyDeployment() *appsv1.Deployment {
	one := int32(1)
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: DeploymentName, Namespace: Namespace, Generation: 0,
			Labels: map[string]string{"goose.dev/version": "v0.2.0"}},
		Spec:   appsv1.DeploymentSpec{Replicas: &one},
		Status: appsv1.DeploymentStatus{Replicas: 1, UpdatedReplicas: 1, AvailableReplicas: 1, ReadyReplicas: 1},
	}
}

func TestDeployRefusesWithoutMetricsChoice(t *testing.T) {
	svc, _ := newSvc(t)
	if _, err := svc.Deploy(context.Background(), Target{}, Options{}); !errors.Is(err, ErrMetricsChoice) {
		t.Fatalf("want ErrMetricsChoice, got %v", err)
	}
	if _, err := svc.Deploy(context.Background(), Target{}, Options{MetricsChoice: ptr(true)}); !errors.Is(err, ErrMetricsDestination) {
		t.Fatalf("want ErrMetricsDestination, got %v", err)
	}
}

func TestBYORequiresAcknowledgementButAllowsDryRun(t *testing.T) {
	svc, c := newSvc(t)
	byo := Target{BYO: true}
	if _, err := svc.Deploy(context.Background(), byo, Options{MetricsChoice: ptr(false)}); !errors.Is(err, ErrNotDisposable) {
		t.Fatalf("want ErrNotDisposable, got %v", err)
	}
	res, err := svc.Deploy(context.Background(), byo, Options{MetricsChoice: ptr(false), DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Applied || len(res.Preview.Objects) < 5 || res.Preview.Boundary == "" || res.Preview.Reset == "" {
		t.Fatalf("bad preview: %+v", res)
	}
	var ns corev1.Namespace
	if err := c.Get(context.Background(), client.ObjectKey{Name: Namespace}, &ns); err == nil {
		t.Fatal("dry run must not create the namespace")
	}
}

func TestDeployInspectUndeploy(t *testing.T) {
	svc, c := newSvc(t)
	ctx := context.Background()
	opts := Options{Version: "v0.2.0", MetricsChoice: ptr(true), MetricsDestination: "https://m.example/ingest", SessionName: "Team A"}

	// Pre-seed the rollout result so the wait completes (no controllers in the fake).
	if _, err := svc.Deploy(ctx, Target{}, Options{Version: "v0.2.0", MetricsChoice: ptr(false), RolloutTimeout: "1ms", DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if err := c.Create(ctx, readyDeployment()); err != nil {
		t.Fatal(err)
	}
	res, err := svc.Deploy(ctx, Target{}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Applied || res.HostKey != "generated-key" || !res.Status.Healthy {
		t.Fatalf("result: %+v", res)
	}
	var d appsv1.Deployment
	_ = c.Get(ctx, client.ObjectKey{Namespace: Namespace, Name: DeploymentName}, &d)
	env := map[string]string{}
	for _, e := range d.Spec.Template.Spec.Containers[0].Env {
		env[e.Name] = e.Value
	}
	if env["GOOSE_METRICS_CONSENT"] != "yes" || env["GOOSE_METRICS_COLLECTOR"] != "http" ||
		env["GOOSE_METRICS_ENDPOINT"] != "https://m.example/ingest" || env["GOOSE_SESSION_NAME"] != "Team A" {
		t.Fatalf("env: %v", env)
	}
	if d.Spec.Template.Spec.Containers[0].Image != DefaultRepository+":v0.2.0" {
		t.Fatalf("image: %s", d.Spec.Template.Spec.Containers[0].Image)
	}

	// Redeploy keeps the existing host key and does not surface it again.
	again, err := svc.Deploy(ctx, Target{}, opts)
	if err != nil || again.HostKey != "" {
		t.Fatalf("redeploy: %+v %v", again, err)
	}

	st, err := svc.Inspect(ctx, Target{})
	if err != nil || !st.Deployed || st.Version != "v0.2.0" {
		t.Fatalf("inspect: %+v %v", st, err)
	}

	play := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "play-1", Labels: map[string]string{PlayAreaLabel: "true"}}}
	_ = c.Create(ctx, play)
	if _, err := svc.Undeploy(ctx, Target{}, UndeployOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, client.ObjectKey{Name: "play-1"}, &corev1.Namespace{}); err != nil {
		t.Fatal("play area must survive a plain undeploy")
	}
	if st, _ := svc.Inspect(ctx, Target{}); st.Deployed {
		t.Fatal("operator should be gone")
	}
	if _, err := svc.Undeploy(ctx, Target{}, UndeployOptions{RemovePlayArea: true}); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, client.ObjectKey{Name: "play-1"}, &corev1.Namespace{}); err == nil {
		t.Fatal("play area should be removed when asked")
	}
}

func TestRenderedManifestIsHardened(t *testing.T) {
	m, err := render(Options{MetricsChoice: ptr(false)}.data(Target{}, "k"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"readOnlyRootFilesystem: true", "runAsNonRoot: true", "/healthz", "/readyz", "cluster-admin", "GOOSE_METRICS_CONSENT"} {
		if !strings.Contains(string(m), want) {
			t.Errorf("manifest missing %q", want)
		}
	}
}
