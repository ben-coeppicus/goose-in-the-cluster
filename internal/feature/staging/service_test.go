package staging

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func newSvc(t *testing.T) (*Service, *content.Service, context.Context) {
	t.Helper()
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = appsv1.AddToScheme(scheme)
	_ = rbacv1.AddToScheme(scheme)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	st := testutil.NewStore(t)
	bus := testutil.NewBus(st)
	cs := content.New(st)
	if _, err := st.Q.CreateContentSource(context.Background(), storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced",
	}); err != nil {
		t.Fatalf("create source: %v", err)
	}
	b := &pkgcontent.Bundle{
		Modules: []module.Module{{
			Slug: "m", Title: "M", CompanySlug: "co", LengthBand: "short",
			Frames: []string{"coop"}, Difficulty: "gentle", Hardening: "relaxed",
			ClusterPaths: []string{"byo"}, ScoringWeights: module.ScoringWeights{Correctness: 1},
			Beats:      []module.Beat{{ID: "b", Title: "B", Kind: "scripted", Trigger: module.Trigger{On: "phase", Phase: "brief"}}},
			Objectives: []module.Objective{{ID: "o", Title: "O", Verb: "fix", Verification: "monitoring", Weight: 1}},
			Staging: module.Staging{
				Namespaces: []string{"play"},
				Manifests: []module.Manifest{{
					APIVersion: "v1", Kind: "ConfigMap", Name: "cm", Namespace: "play",
					Spec: map[string]any{"data": map[string]any{"k": "v"}},
				}},
				RBAC: map[string]module.RBACRef{"intern": {Kind: "Role", Name: "goose-intern"}},
			},
		}},
	}
	if err := cs.LoadBundle(context.Background(), content.OfficialSourceID, b); err != nil {
		t.Fatalf("load bundle: %v", err)
	}
	return New(c, st, bus, cs), cs, context.Background()
}

func TestPreviewApplyFlow(t *testing.T) {
	svc, _, ctx := newSvc(t)
	preview, err := svc.Preview(ctx, api.StagingPreviewRequest{ModuleSlug: "m"})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.ConfirmationToken == "" || len(preview.Namespaces) != 1 {
		t.Fatalf("bad preview: %+v", preview)
	}

	// Apply without a valid token is rejected.
	if _, err := svc.Apply(ctx, api.StagingApplyRequest{ModuleSlug: "m", ConfirmationToken: "bogus"}); err == nil {
		t.Fatal("expected confirmation-required rejection")
	}

	job, err := svc.Apply(ctx, api.StagingApplyRequest{ModuleSlug: "m", ConfirmationToken: preview.ConfirmationToken})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if job.State != api.StagingJobStateSucceeded {
		t.Fatalf("job state: %s", job.State)
	}

	// Token is single-use.
	if _, err := svc.Apply(ctx, api.StagingApplyRequest{ModuleSlug: "m", ConfirmationToken: preview.ConfirmationToken}); err == nil {
		t.Fatal("expected token reuse rejection")
	}

	got, err := svc.GetJob(ctx, job.Id)
	if err != nil || got.State != api.StagingJobStateSucceeded {
		t.Fatalf("get job: %v %+v", err, got)
	}
}

func TestRoleBindingsIdempotent(t *testing.T) {
	svc, _, ctx := newSvc(t)
	ref := module.RBACRef{Kind: "Role", Name: "sre-role"}
	for i := 0; i < 2; i++ { // second pass must not fail
		if err := svc.applyRBAC(ctx, "sre", ref, []string{"play-a", "play-b"}); err != nil {
			t.Fatal(err)
		}
	}
	var rbs rbacv1.RoleBindingList
	if err := svc.client.List(ctx, &rbs); err != nil || len(rbs.Items) != 2 {
		t.Fatalf("want 2 rolebindings, got %d (%v)", len(rbs.Items), err)
	}
	if g := rbs.Items[0].Subjects[0]; g.Kind != "Group" || g.Name != "goose:role:sre" {
		t.Fatalf("bad subject %+v", g)
	}
	if err := svc.applyRBAC(ctx, "sre", module.RBACRef{Kind: "ClusterRole", Name: "sre-cr"}, nil); err != nil {
		t.Fatal(err)
	}
	var crbs rbacv1.ClusterRoleBindingList
	if err := svc.client.List(ctx, &crbs); err != nil || len(crbs.Items) != 1 {
		t.Fatalf("want 1 clusterrolebinding, got %d (%v)", len(crbs.Items), err)
	}
}
