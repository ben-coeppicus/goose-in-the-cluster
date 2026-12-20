package content

import (
	"context"
	"testing"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// TestOfficialLaunchContent loads the real embedded launch set and checks the
// designed counts and that every module is internally consistent.
func TestOfficialLaunchContent(t *testing.T) {
	st := testutil.NewStore(t)
	svc := New(st)
	ctx := context.Background()
	if err := svc.LoadOfficial(ctx, contentfs.Official); err != nil {
		t.Fatalf("load official launch content: %v", err)
	}

	mods, err := svc.Modules(ctx, func(m module.Module) bool { return true })
	if err != nil {
		t.Fatalf("modules: %v", err)
	}
	if len(mods) != 5 {
		t.Fatalf("expected 5 launch modules, got %d", len(mods))
	}
	companies, _ := svc.Companies(ctx)
	if len(companies) != 4 {
		t.Fatalf("expected 4 companies, got %d", len(companies))
	}
	roles, _ := svc.Roles(ctx)
	if len(roles) != 8 {
		t.Fatalf("expected 8 roles, got %d", len(roles))
	}
	badges, _ := svc.Badges(ctx)
	if len(badges) != 56 {
		t.Fatalf("expected 56 badges, got %d", len(badges))
	}
	packs, _ := svc.ChaosPacks(ctx)
	if len(packs) != 4 {
		t.Fatalf("expected 4 chaos packs, got %d", len(packs))
	}
	campaigns, _ := svc.Campaigns(ctx)
	if len(campaigns) != 1 {
		t.Fatalf("expected 1 campaign, got %d", len(campaigns))
	}

	// The flagship module is fully playable: beats, objectives, checks, staging.
	m, err := svc.InternalModule(ctx, "the-night-outage")
	if err != nil {
		t.Fatalf("night outage: %v", err)
	}
	if len(m.Beats) == 0 || len(m.Objectives) == 0 || len(m.Staging.Namespaces) == 0 {
		t.Fatalf("flagship module incomplete: %+v", m)
	}
}
