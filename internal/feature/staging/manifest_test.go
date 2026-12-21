package staging

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func fullSvc(t *testing.T) (*Service, client.Client) {
	t.Helper()
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = appsv1.AddToScheme(scheme)
	_ = batchv1.AddToScheme(scheme)
	_ = rbacv1.AddToScheme(scheme)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	st := testutil.NewStore(t)
	return New(c, st, testutil.NewBus(st), nil), c
}

// A real API server rejects a Deployment whose selector/template are not under
// spec, so the module's `spec:` must be nested for workload kinds.
func TestApplyManifestNestsSpecForWorkloadKinds(t *testing.T) {
	svc, c := fullSvc(t)
	ctx := context.Background()
	labels := map[string]any{"app": "x"}
	must := func(mf module.Manifest) {
		t.Helper()
		if err := svc.applyManifest(ctx, mf); err != nil {
			t.Fatal(err)
		}
	}
	must(module.Manifest{APIVersion: "apps/v1", Kind: "Deployment", Name: "x", Namespace: "n", Spec: map[string]any{
		"replicas": int64(2), "selector": map[string]any{"matchLabels": labels},
		"template": map[string]any{"metadata": map[string]any{"labels": labels},
			"spec": map[string]any{"containers": []any{map[string]any{"name": "x", "image": "img:1"}}}},
	}})
	must(module.Manifest{APIVersion: "v1", Kind: "Service", Name: "x", Namespace: "n", Spec: map[string]any{
		"selector": labels, "ports": []any{map[string]any{"port": int64(80), "targetPort": int64(8080)}},
	}})
	must(module.Manifest{APIVersion: "batch/v1", Kind: "CronJob", Name: "x", Namespace: "n", Spec: map[string]any{
		"schedule": "0 2 * * *",
		"jobTemplate": map[string]any{"spec": map[string]any{"template": map[string]any{"spec": map[string]any{
			"restartPolicy": "OnFailure", "containers": []any{map[string]any{"name": "t", "image": "img:2"}}}}}},
	}})

	var d appsv1.Deployment
	if err := c.Get(ctx, client.ObjectKey{Namespace: "n", Name: "x"}, &d); err != nil {
		t.Fatal(err)
	}
	if d.Spec.Replicas == nil || *d.Spec.Replicas != 2 || d.Spec.Template.Spec.Containers[0].Image != "img:1" {
		t.Fatalf("deployment spec not nested: %+v", d.Spec)
	}
	var s corev1.Service
	_ = c.Get(ctx, client.ObjectKey{Namespace: "n", Name: "x"}, &s)
	if len(s.Spec.Ports) != 1 || s.Spec.Selector["app"] != "x" {
		t.Fatalf("service spec not nested: %+v", s.Spec)
	}
	var cj batchv1.CronJob
	_ = c.Get(ctx, client.ObjectKey{Namespace: "n", Name: "x"}, &cj)
	if cj.Spec.Schedule != "0 2 * * *" {
		t.Fatalf("cronjob spec not nested: %+v", cj.Spec)
	}
}

// ConfigMap/Secret/Role/RoleBinding/ServiceAccount carry their fields at the
// top level of the object, not under spec.
func TestApplyManifestKeepsTopLevelBodyForDataAndRBACKinds(t *testing.T) {
	svc, c := fullSvc(t)
	ctx := context.Background()
	if err := svc.applyManifest(ctx, module.Manifest{APIVersion: "v1", Kind: "ConfigMap", Name: "cm", Namespace: "n",
		Spec: map[string]any{"data": map[string]any{"k": "v"}}}); err != nil {
		t.Fatal(err)
	}
	if err := svc.applyManifest(ctx, module.Manifest{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "Role", Name: "r", Namespace: "n",
		Spec: map[string]any{"rules": []any{map[string]any{"apiGroups": []any{"batch"}, "resources": []any{"cronjobs"}, "verbs": []any{"get"}}}}}); err != nil {
		t.Fatal(err)
	}
	var cm corev1.ConfigMap
	_ = c.Get(ctx, client.ObjectKey{Namespace: "n", Name: "cm"}, &cm)
	if cm.Data["k"] != "v" {
		t.Fatalf("configmap data lost: %+v", cm)
	}
	var r rbacv1.Role
	_ = c.Get(ctx, client.ObjectKey{Namespace: "n", Name: "r"}, &r)
	if len(r.Rules) != 1 || r.Rules[0].Verbs[0] != "get" {
		t.Fatalf("role rules lost: %+v", r)
	}
}

func TestStagedSecretCarriesTheFingerprintOfItsOriginalData(t *testing.T) {
	svc, c := fullSvc(t)
	ctx := context.Background()
	sd := map[string]any{"DB_USER": "records", "DB_PASSWORD": "honkart-was-here-2am"}
	if err := svc.applyManifest(ctx, module.Manifest{APIVersion: "v1", Kind: "Secret", Name: "records-db", Namespace: "n",
		Spec: map[string]any{"type": "Opaque", "stringData": sd}}); err != nil {
		t.Fatal(err)
	}
	var s corev1.Secret
	if err := c.Get(ctx, client.ObjectKey{Namespace: "n", Name: "records-db"}, &s); err != nil {
		t.Fatal(err)
	}
	want := cluster.FingerprintStrings(map[string]string{"DB_USER": "records", "DB_PASSWORD": "honkart-was-here-2am"})
	if got := s.Annotations[cluster.OriginalHashAnnotation]; got != want {
		t.Fatalf("annotation %q, want %q", got, want)
	}
}

// Staging is re-run on a reset and on resume: applying the same manifest twice
// must update in place, not fail with AlreadyExists, and keep the secret
// fingerprint of the original data.
func TestApplyManifestIsIdempotent(t *testing.T) {
	svc, c := fullSvc(t)
	ctx := context.Background()
	mfs := []module.Manifest{
		{APIVersion: "v1", Kind: "ConfigMap", Name: "cm", Namespace: "n", Spec: map[string]any{"data": map[string]any{"k": "v"}}},
		{APIVersion: "v1", Kind: "Secret", Name: "sec", Namespace: "n", Spec: map[string]any{"stringData": map[string]any{"token": "abc"}}},
		{APIVersion: "v1", Kind: "Service", Name: "svc", Namespace: "n", Spec: map[string]any{
			"selector": map[string]any{"app": "x"}, "ports": []any{map[string]any{"port": int64(80)}}}},
	}
	for round := 0; round < 2; round++ {
		for _, mf := range mfs {
			if err := svc.applyManifest(ctx, mf); err != nil {
				t.Fatalf("round %d, %s/%s: %v", round, mf.Kind, mf.Name, err)
			}
		}
	}
	var sec corev1.Secret
	if err := c.Get(ctx, client.ObjectKey{Namespace: "n", Name: "sec"}, &sec); err != nil {
		t.Fatal(err)
	}
	if len(sec.Annotations) == 0 {
		t.Errorf("secret lost its fingerprint annotation after a re-apply")
	}
}

// A kind the stager does not know is refused loudly: guessing between "fields
// at the top level" and "fields under spec" would stage a silently empty object.
func TestApplyManifestRefusesAnUnknownKind(t *testing.T) {
	svc, _ := fullSvc(t)
	err := svc.applyManifest(context.Background(), module.Manifest{
		APIVersion: "v1", Kind: "Endpoints", Name: "e", Namespace: "n", Spec: map[string]any{"subsets": []any{}},
	})
	if err == nil {
		t.Fatal("want an error for an unsupported kind")
	}
}
