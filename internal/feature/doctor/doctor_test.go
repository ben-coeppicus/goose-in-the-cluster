package doctor

import (
	"context"
	"errors"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	authv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
)

func checker(allowed bool, version string, objs ...client.Object) *Checker {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, cl client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			if r, ok := obj.(*authv1.SelfSubjectAccessReview); ok {
				r.Status.Allowed = allowed
				return nil
			}
			return cl.Create(ctx, obj, opts...)
		},
	}).Build()
	return &Checker{
		LoadConfig:    func(deploy.Target) (*rest.Config, error) { return &rest.Config{Host: "https://k"}, nil },
		NewClient:     func(*rest.Config) (client.Client, error) { return c, nil },
		ServerVersion: func(context.Context, *rest.Config) (string, error) { return version, nil },
		LookPath:      func(string) (string, error) { return "/usr/bin/kubectl", nil },
		CLIVersion:    "v0.2.1",
		Now:           func() time.Time { return time.Unix(0, 0) },
	}
}

func healthyOperator(version string) *appsv1.Deployment {
	one := int32(1)
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: deploy.DeploymentName, Namespace: deploy.Namespace, Labels: map[string]string{"goose.dev/version": version}},
		Spec:       appsv1.DeploymentSpec{Replicas: &one},
		Status:     appsv1.DeploymentStatus{Replicas: 1, UpdatedReplicas: 1, AvailableReplicas: 1, ReadyReplicas: 1},
	}
}

func byName(r Report, n string) Check {
	for _, c := range r.Checks {
		if c.Name == n {
			return c
		}
	}
	return Check{}
}

func TestAllGreen(t *testing.T) {
	r := checker(true, "v1.30.2+k3s1", healthyOperator("v0.2.7")).Run(context.Background(), deploy.Target{})
	if !r.Ready() || len(r.Failed()) != 0 {
		t.Fatalf("expected ready: %+v", r.Checks)
	}
	if len(r.Checks) != 7 {
		t.Fatalf("checks: %d", len(r.Checks))
	}
	if api := r.API(); !api.Ready || len(api.Checks) != 7 {
		t.Fatalf("api mapping: %+v", api)
	}
}

func TestBlockingVsWarning(t *testing.T) {
	k := checker(true, "v1.30.0", healthyOperator("v0.2.0"))
	k.LookPath = func(string) (string, error) { return "", errors.New("nope") }
	r := k.Run(context.Background(), deploy.Target{})
	if !r.Ready() || len(r.Warnings()) != 1 || r.Warnings()[0].Name != CheckToolPresent {
		t.Fatalf("missing kubectl must only warn: %+v", r.Checks)
	}

	r = checker(true, "v1.30.0").Run(context.Background(), deploy.Target{})
	if r.Ready() || byName(r, CheckOperator).Passed {
		t.Fatal("undeployed operator must block")
	}
}

func TestFailures(t *testing.T) {
	if r := checker(false, "v1.30.0").Run(context.Background(), deploy.Target{}); byName(r, CheckCredentials).Passed || r.Ready() {
		t.Fatal("denied permissions must block")
	}
	if r := checker(true, "v1.20.1").Run(context.Background(), deploy.Target{}); byName(r, CheckClusterVersion).Passed {
		t.Fatal("old cluster must fail")
	}
	if r := checker(true, "v1.30.0", healthyOperator("v0.3.0")).Run(context.Background(), deploy.Target{}); byName(r, CheckCompat).Passed {
		t.Fatal("minor mismatch must fail compat")
	}
	k := checker(true, "v1.30.0")
	k.ServerVersion = func(context.Context, *rest.Config) (string, error) { return "", errors.New("dial tcp: refused") }
	r := k.Run(context.Background(), deploy.Target{})
	if byName(r, CheckReachable).Passed || r.Ready() || byName(r, CheckCredentials).Detail == "" {
		t.Fatalf("unreachable: %+v", r.Checks)
	}
	k = checker(true, "v1.30.0")
	k.LoadConfig = func(deploy.Target) (*rest.Config, error) { return nil, errors.New("no kubeconfig") }
	if r := k.Run(context.Background(), deploy.Target{}); byName(r, CheckKubeconfig).Passed || len(r.Checks) != 7 {
		t.Fatalf("kubeconfig: %+v", r.Checks)
	}
}

func TestCompatible(t *testing.T) {
	for _, c := range []struct {
		cli, op string
		want    bool
	}{{"v1.2.3", "1.2.9", true}, {"v1.2.3", "v1.3.0", false}, {"dev", "v9.9.9", true}, {"v2.0.0", "v1.0.0", false}} {
		if got, _ := Compatible(c.cli, c.op); got != c.want {
			t.Errorf("Compatible(%s,%s)=%v", c.cli, c.op, got)
		}
	}
}
