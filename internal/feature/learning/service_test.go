package learning

import (
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

func TestAbilityKindsAndExhaustion(t *testing.T) {
	svc, st, ctx := newSvc(t)
	p := seedPlayer(t, st, ctx, "Ada", "")

	// One ability per kind, unlimited uses.
	for _, k := range []string{"report", "favor", "intervention", "shortcut"} {
		if err := st.Q.GrantAbility(ctx, storegen.GrantAbilityParams{
			PlayerID: p.ID, AbilityID: "ab-" + k, Kind: k, Name: "Ability " + k, Description: "desc",
		}); err != nil {
			t.Fatalf("grant: %v", err)
		}
	}
	grants, err := svc.ListAbilities(ctx, p.ID)
	if err != nil || len(grants) != 4 {
		t.Fatalf("list abilities: %v %d", err, len(grants))
	}
	for _, k := range []string{"report", "favor", "intervention", "shortcut"} {
		res, err := svc.ActivateAbility(ctx, p.ID, "ab-"+k)
		if err != nil {
			t.Fatalf("activate %s: %v", k, err)
		}
		if string(res.Kind) != k {
			t.Fatalf("kind: %s", res.Kind)
		}
		switch k {
		case "report":
			if res.Report == nil {
				t.Fatal("report payload missing")
			}
		case "favor":
			if res.Line == nil {
				t.Fatal("favor line missing")
			}
		case "intervention":
			if res.Effect == nil {
				t.Fatal("intervention effect missing")
			}
		case "shortcut":
			if res.Helper == nil {
				t.Fatal("shortcut helper missing")
			}
		}
	}

	// A limited ability exhausts after its last use.
	one := int64(1)
	if err := st.Q.GrantAbility(ctx, storegen.GrantAbilityParams{
		PlayerID: p.ID, AbilityID: "ab-limited", Kind: "report", Name: "Limited", UsesLeft: &one,
	}); err != nil {
		t.Fatalf("grant limited: %v", err)
	}
	if _, err := svc.ActivateAbility(ctx, p.ID, "ab-limited"); err != nil {
		t.Fatalf("first use: %v", err)
	}
	_, err = svc.ActivateAbility(ctx, p.ID, "ab-limited")
	if e, ok := err.(*apperr.Error); !ok || e.Code != apperr.CodeAbilityExhausted {
		t.Fatalf("expected ability-exhausted, got %v", err)
	}

	// Unknown grant is not found.
	if _, err := svc.ActivateAbility(ctx, p.ID, "nope"); err == nil {
		t.Fatal("expected not-found")
	}

	// Usage is public evidence.
	evs, err := st.Q.ListEventsByType(ctx, storegen.ListEventsByTypeParams{Type: "ability.activated", Limit: 20})
	if err != nil || len(evs) == 0 {
		t.Fatalf("ability.activated events: %v %d", err, len(evs))
	}
}
