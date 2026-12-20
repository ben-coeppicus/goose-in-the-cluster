package extensions

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
	pkgscoring "github.com/ben-coeppicus/goose-in-the-cluster/pkg/scoring"
	pkgskin "github.com/ben-coeppicus/goose-in-the-cluster/pkg/skin"
)

func newSvc(t *testing.T) (*Service, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	cs := content.New(st)
	ctx := context.Background()
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced",
	}); err != nil {
		t.Fatalf("create source: %v", err)
	}
	b := &pkgcontent.Bundle{
		ChaosPacks: []pkgchaos.Pack{{
			Slug: "night-outage", Title: "The Night Outage", Description: "After-hours mischief.",
			Layers: []string{pkgchaos.LayerWorkload, pkgchaos.LayerInfrastructure},
			Incidents: []pkgchaos.Incident{{
				ID: "crashloop", Title: "CrashLoopBackHonk", Layer: pkgchaos.LayerWorkload,
				Cost: 10, Severity: "medium",
				Effect: pkgchaos.Effect{Kind: "restartPod", Params: map[string]string{"namespace": "play"}},
			}},
		}},
		ScoringVariants: []pkgscoring.Variant{{
			Slug: "speed-run", Title: "Speed Run", Frames: []string{"race"},
			Weights: module.ScoringWeights{Speed: 0.5, Correctness: 0.5},
		}},
		Skins: []pkgskin.Skin{{
			Slug: "spooky", Title: "Spooky Season", ModuleSlugs: []string{"m"}, CompanySlug: "co",
		}},
	}
	if err := cs.LoadBundle(ctx, content.OfficialSourceID, b); err != nil {
		t.Fatalf("load bundle: %v", err)
	}
	return New(cs), ctx
}

func TestChaosPacks(t *testing.T) {
	svc, ctx := newSvc(t)

	packs, err := svc.ListChaosPacks(ctx, api.ListChaosPacksParams{})
	if err != nil || len(packs) != 1 {
		t.Fatalf("packs: %v len=%d", err, len(packs))
	}
	p := packs[0]
	if p.Slug != "night-outage" || p.SourceId != content.OfficialSourceID || len(p.Incidents) != 1 {
		t.Fatalf("bad pack: %+v", p)
	}

	got, err := svc.GetChaosPack(ctx, "night-outage")
	if err != nil || got.Slug != p.Slug || got.Incidents[0].Id != "crashloop" || got.Incidents[0].Cost != 10 {
		t.Fatalf("get pack: %v %+v", err, got)
	}

	// The layer filter keeps packs reaching that layer and drops the rest.
	workload := api.ChaosLayerWorkload
	filtered, err := svc.ListChaosPacks(ctx, api.ListChaosPacksParams{Layer: &workload})
	if err != nil || len(filtered) != 1 {
		t.Fatalf("layer filter: %v len=%d", err, len(filtered))
	}
	security := api.ChaosLayerSecurity
	none, err := svc.ListChaosPacks(ctx, api.ListChaosPacksParams{Layer: &security})
	if err != nil || len(none) != 0 {
		t.Fatalf("layer filter miss: %v len=%d", err, len(none))
	}

	// Missing pack is a clean not-found.
	if _, err := svc.GetChaosPack(ctx, "nope"); err == nil {
		t.Fatal("expected not-found for missing pack")
	}
}

func TestScoringVariantsAndSkins(t *testing.T) {
	svc, ctx := newSvc(t)

	variants, err := svc.ListScoringVariants(ctx)
	if err != nil || len(variants) != 1 {
		t.Fatalf("variants: %v len=%d", err, len(variants))
	}
	v := variants[0]
	if v.Slug != "speed-run" || v.SourceId != content.OfficialSourceID || v.Weights.Speed != 0.5 {
		t.Fatalf("bad variant: %+v", v)
	}
	if v.Frames == nil || len(*v.Frames) != 1 {
		t.Fatalf("variant frames lost: %+v", v)
	}

	skins, err := svc.ListSkins(ctx, api.ListSkinsParams{})
	if err != nil || len(skins) != 1 {
		t.Fatalf("skins: %v len=%d", err, len(skins))
	}
	sk := skins[0]
	if sk.Slug != "spooky" || sk.SourceId != content.OfficialSourceID || sk.CompanySlug == nil || *sk.CompanySlug != "co" {
		t.Fatalf("bad skin: %+v", sk)
	}

	// The module filter keeps skins restyling that module and drops the rest.
	m := "m"
	byModule, err := svc.ListSkins(ctx, api.ListSkinsParams{ModuleSlug: &m})
	if err != nil || len(byModule) != 1 {
		t.Fatalf("module filter: %v len=%d", err, len(byModule))
	}
	other := "other"
	none, err := svc.ListSkins(ctx, api.ListSkinsParams{ModuleSlug: &other})
	if err != nil || len(none) != 0 {
		t.Fatalf("module filter miss: %v len=%d", err, len(none))
	}
}

func TestValidateContentRequiresRepoURL(t *testing.T) {
	svc, ctx := newSvc(t)
	if _, err := svc.ValidateContent(ctx, api.ValidateContentJSONRequestBody{}); err == nil {
		t.Fatal("expected invalid-request for missing repoUrl")
	}
}
