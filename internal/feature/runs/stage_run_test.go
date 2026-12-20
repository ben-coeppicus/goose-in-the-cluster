package runs

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/staging"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func cm(name, ns string, forObj ...string) module.Manifest {
	return module.Manifest{APIVersion: "v1", Kind: "ConfigMap", Name: name, Namespace: ns, ForObjectives: forObj}
}

// A solo run does not stage the broken state that exists only for folded
// objectives, but still stages shared and live ones.
func TestStageForRunSkipsFoldedOnlyManifests(t *testing.T) {
	ctx := context.Background()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	cs := content.New(st)
	_, _ = st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced"})
	m := sixTaskModule()
	m.Title, m.CompanySlug, m.LengthBand = "M", "co", "short"
	m.Frames, m.Difficulty, m.Hardening = []string{"coop"}, "gentle", "relaxed"
	m.ClusterPaths = []string{"byo"}
	m.ScoringWeights = module.ScoringWeights{Correctness: 1}
	m.Staging = module.Staging{Namespaces: []string{"play"}, Manifests: []module.Manifest{
		cm("shared", "play"), cm("live-only", "play", "t5"), cm("mixed", "play", "t5", "t6"),
		cm("folded-only", "play", "t1"),
	}}
	if err := cs.LoadBundle(ctx, content.OfficialSourceID, &pkgcontent.Bundle{Modules: []module.Module{m}}); err != nil {
		t.Fatal(err)
	}
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	s := &Service{st: st, bus: bus, content: cs, scoring: scoring.New(st, bus), staging: staging.New(c, st, bus, cs)}

	flock := testutil.SeedFlock(t, st, "f")
	host := testutil.SeedPlayer(t, st, "solo", "sre", flock.ID)
	run := testutil.SeedRun(t, st, flock.ID, "coop", "adventure")
	if err := s.populate(ctx, run.ID, m, "coop", flock.ID, host.ID, true); err != nil {
		t.Fatal(err)
	}
	folded := s.foldedRefs(ctx, run.ID)
	if len(folded) != 2 {
		t.Fatalf("want 2 folded objectives, got %v", folded)
	}
	// Author the folded-only manifest against whatever really got folded.
	for ref := range folded {
		m.Staging.Manifests[3].ForObjectives = []string{ref}
	}
	m.Staging.Manifests[2].ForObjectives = []string{"t5", firstKey(folded)}
	if err := cs.LoadBundle(ctx, content.OfficialSourceID, &pkgcontent.Bundle{Modules: []module.Module{m}}); err != nil {
		t.Fatal(err)
	}
	if err := s.stageForRun(ctx, run.ID, m, nil); err != nil {
		t.Fatal(err)
	}
	has := func(name string) bool {
		var got corev1.ConfigMap
		return c.Get(ctx, client.ObjectKey{Namespace: "play", Name: name}, &got) == nil
	}
	for name, want := range map[string]bool{"shared": true, "live-only": true, "mixed": true, "folded-only": false} {
		if has(name) != want {
			t.Errorf("manifest %s staged=%v, want %v", name, has(name), want)
		}
	}
}

func firstKey(m map[string]bool) string {
	for k := range m {
		return k
	}
	return ""
}
