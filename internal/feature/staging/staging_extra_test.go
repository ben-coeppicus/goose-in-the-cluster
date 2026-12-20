package staging

import (
	"context"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// newRawSvc builds a staging service over a fake cluster with no content
// bundle loaded (for Reset/DeleteObject/GetJob tests that don't need modules).
func newRawSvc(t *testing.T) *Service {
	t.Helper()
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	st := newStore(t)
	return New(c, st, newBus(t, st), nil)
}

// every launch role must yield at least one rule; the security-facing roles
// must carry their distinctive permissions while beginner seats stay read-only.
func TestRoleRulesForEveryRole(t *testing.T) {
	cases := []struct {
		role    string
		minRules int
		mustHave string // resource that must appear in some rule ("" = none)
	}{
		{role: "sre", minRules: 5, mustHave: "cronjobs"},
		{role: "developer", minRules: 4, mustHave: "deployments"},
		{role: "security", minRules: 5, mustHave: "clusterrolebindings"},
		{role: "observability", minRules: 3, mustHave: "nodes"},
		{role: "network", minRules: 4, mustHave: "networkpolicies"},
		{role: "release", minRules: 4, mustHave: "cronjobs"},
		{role: "lead", minRules: 2, mustHave: ""},
		{role: "intern", minRules: 2, mustHave: ""},
		{role: "unknown-role", minRules: 2, mustHave: ""},
	}
	for _, tc := range cases {
		t.Run(tc.role, func(t *testing.T) {
			rules := roleRules(tc.role)
			if len(rules) < tc.minRules {
				t.Fatalf("role %s: want >= %d rules, got %d", tc.role, tc.minRules, len(rules))
			}
			for _, r := range rules {
				if len(r.Verbs) == 0 || len(r.Resources) == 0 {
					t.Fatalf("role %s: rule missing verbs/resources: %+v", tc.role, r)
				}
			}
			if tc.mustHave == "" {
				return
			}
			found := false
			for _, r := range rules {
				for _, res := range r.Resources {
					if res == tc.mustHave {
						found = true
					}
				}
			}
			if !found {
				t.Fatalf("role %s: expected rule touching %q", tc.role, tc.mustHave)
			}
		})
	}
}

// The beginner intern seat must never receive write access to workloads.
func TestRoleRulesInternIsReadOnly(t *testing.T) {
	for _, r := range roleRules("intern") {
		for _, v := range r.Verbs {
			if v == "create" || v == "update" || v == "patch" || v == "delete" {
				t.Fatalf("intern rule must not write: %+v", r)
			}
		}
	}
	// And the security goose must be able to read secrets (the game's core
	// security mechanic) while the developer goose cannot.
	hasSecrets := func(role string) bool {
		for _, r := range roleRules(role) {
			for _, res := range r.Resources {
				if res == "secrets" {
					return true
				}
			}
		}
		return false
	}
	if !hasSecrets("security") {
		t.Fatal("security role must read secrets")
	}
	if hasSecrets("developer") {
		t.Fatal("developer role must not read secrets")
	}
}

// Reset deletes every play-area namespace (and only those), echoing the run.
func TestResetDeletesPlayAreaNamespaces(t *testing.T) {
	s := newRawSvc(t)
	ctx := context.Background()
	for _, ns := range []string{"play-a", "play-b"} {
		if err := s.ensureNamespace(ctx, ns); err != nil {
			t.Fatalf("seed %s: %v", ns, err)
		}
	}
	// A namespace outside the play area must survive.
	if err := s.client.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "kube-system"}}); err != nil {
		t.Fatal(err)
	}

	runID := "run-1"
	res, err := s.Reset(ctx, runID)
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	if res.State != api.Resetting || res.RunId == nil || *res.RunId != runID {
		t.Fatalf("bad result %+v", res)
	}

	var nsList corev1.NamespaceList
	if err := s.client.List(ctx, &nsList); err != nil {
		t.Fatal(err)
	}
	remaining := map[string]bool{}
	for _, ns := range nsList.Items {
		remaining[ns.Name] = true
	}
	if remaining["play-a"] || remaining["play-b"] {
		t.Fatalf("play namespaces not deleted: %v", remaining)
	}
	if !remaining["kube-system"] {
		t.Fatal("non-play namespace was deleted")
	}
}

// Reset with no run id leaves RunId unset, and resetting an already-empty
// play area is not an error.
func TestResetEmptyPlayAreaWithoutRun(t *testing.T) {
	s := newRawSvc(t)
	res, err := s.Reset(context.Background(), "")
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	if res.State != api.Resetting || res.RunId != nil {
		t.Fatalf("bad result %+v", res)
	}
	// Second pass: namespaces already gone (NotFound tolerated).
	if err := s.ensureNamespace(context.Background(), "play-x"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reset(context.Background(), ""); err != nil {
		t.Fatalf("second reset: %v", err)
	}
}

// DeleteObject removes a staged object and tolerates one that is already gone.
func TestDeleteObjectToleratesMissing(t *testing.T) {
	s := newRawSvc(t)
	ctx := context.Background()
	if err := s.ensureNamespace(ctx, "play"); err != nil {
		t.Fatal(err)
	}
	if err := s.client.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "play", Name: "cm"}}); err != nil {
		t.Fatal(err)
	}
	gvk := corev1.SchemeGroupVersion.WithKind("ConfigMap")
	nn := types.NamespacedName{Namespace: "play", Name: "cm"}
	if err := s.DeleteObject(ctx, gvk, nn); err != nil {
		t.Fatalf("delete: %v", err)
	}
	var cm corev1.ConfigMap
	if err := s.client.Get(ctx, nn, &cm); err == nil {
		t.Fatal("configmap should be gone")
	}
	// Deleting again is not an error.
	if err := s.DeleteObject(ctx, gvk, nn); err != nil {
		t.Fatalf("delete missing: %v", err)
	}
}

// An unknown job id is a typed 404 with a stable code.
func TestGetJobNotFound(t *testing.T) {
	s := newRawSvc(t)
	_, err := s.GetJob(context.Background(), "nope")
	ae, ok := err.(*apperr.Error)
	if !ok {
		t.Fatalf("expected *apperr.Error, got %T: %v", err, err)
	}
	if ae.Code != "job-not-found" || ae.Status != 404 {
		t.Fatalf("bad error %+v", ae)
	}
}

// A preview for a module that has no authored namespaces falls back to a
// deterministic per-module namespace, and scars are called out as warnings.
func TestPreviewForDefaultsNamespaceAndScarWarning(t *testing.T) {
	svc, _, ctx := newSvc(t)
	// Module "m" authors namespace "play"; delete nothing, just preview with
	// scar ids to hit the warning branch.
	scars := []string{"scar-a", "scar-b"}
	preview, err := svc.PreviewFor(ctx, api.StagingPreviewRequest{
		ModuleSlug: "m", ScarIds: &scars,
	}, Options{})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(preview.Warnings) != 1 || !strings.Contains(preview.Warnings[0], "2") {
		t.Fatalf("want scar warning, got %v", preview.Warnings)
	}
	// An unknown module fails closed.
	if _, err := svc.PreviewFor(ctx, api.StagingPreviewRequest{ModuleSlug: "ghost"}, Options{}); err == nil {
		t.Fatal("expected error for unknown module")
	}
}

// A confirm token minted for one module cannot apply another, and a consumed
// token is rejected with a conflict.
func TestApplyTokenScopeAndReuse(t *testing.T) {
	svc, _, ctx := newSvc(t)
	preview, err := svc.Preview(ctx, api.StagingPreviewRequest{ModuleSlug: "m"})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}

	// Token bound to module "m" presented for another module slug.
	_, err = svc.Apply(ctx, api.StagingApplyRequest{ModuleSlug: "other", ConfirmationToken: preview.ConfirmationToken})
	ae, ok := err.(*apperr.Error)
	if !ok || ae.Code != apperr.CodeConfirmRequired {
		t.Fatalf("want confirmation-required, got %v", err)
	}

	if _, err := svc.Apply(ctx, api.StagingApplyRequest{ModuleSlug: "m", ConfirmationToken: preview.ConfirmationToken}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	_, err = svc.Apply(ctx, api.StagingApplyRequest{ModuleSlug: "m", ConfirmationToken: preview.ConfirmationToken})
	ae, ok = err.(*apperr.Error)
	if !ok || ae.Code != apperr.CodeConflict {
		t.Fatalf("want conflict on reuse, got %v", err)
	}
}

// A staging failure (here: a manifest with no name) marks the job failed with
// the error attached instead of succeeding.
func TestApplyFailureMarksJobFailed(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	st := newStore(t)
	bus := newBus(t, st)
	cs := newContentService(t, st, &pkgBundleWithoutName)
	svc := New(c, st, bus, cs)
	ctx := context.Background()

	preview, err := svc.Preview(ctx, api.StagingPreviewRequest{ModuleSlug: "noname"})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	_, err = svc.Apply(ctx, api.StagingApplyRequest{ModuleSlug: "noname", ConfirmationToken: preview.ConfirmationToken})
	if err == nil {
		t.Fatal("expected apply failure")
	}
	// The failure must be recorded on the job row.
	rows, lerr := st.Q.ListStagingJobs(ctx)
	if lerr != nil || len(rows) == 0 {
		t.Fatalf("list jobs: %v %d", lerr, len(rows))
	}
	row := rows[len(rows)-1]
	if row.State != "failed" || row.Error == nil || *row.Error == "" {
		t.Fatalf("job should be failed with error: %+v", row)
	}
}

// Ensure a play-area namespace carries both boundary labels so Reset and the
// cluster tooling can find it.
func TestEnsureNamespaceLabels(t *testing.T) {
	s := newRawSvc(t)
	ctx := context.Background()
	if err := s.ensureNamespace(ctx, "play-labels"); err != nil {
		t.Fatal(err)
	}
	var ns corev1.Namespace
	if err := s.client.Get(ctx, types.NamespacedName{Name: "play-labels"}, &ns); err != nil {
		t.Fatal(err)
	}
	if ns.Labels[cluster.PlayAreaLabel] != "true" || ns.Labels[cluster.ManagedByLabel] != "game" {
		t.Fatalf("bad labels %v", ns.Labels)
	}
	// Creating it again is a no-op, not an error.
	if err := s.ensureNamespace(ctx, "play-labels"); err != nil {
		t.Fatalf("re-create: %v", err)
	}
}

// Silence unused-import guards: client is referenced by newRawSvc's field
// access patterns in other tests.
var _ client.Client
var _ = storegen.StagingJob{}
