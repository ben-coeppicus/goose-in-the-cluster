package story

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type fakeAid struct {
	kinds   []gathering.AidKind
	targets []string
}

func (f *fakeAid) RecordAid(_ context.Context, k gathering.AidKind, _, target string) (float64, error) {
	f.kinds, f.targets = append(f.kinds, k), append(f.targets, target)
	return 3, nil
}

func TestFindingSharedWithAnotherFlockRecordsAid(t *testing.T) {
	s, st, ctx := newSvc(t)
	aid := &fakeAid{}
	s.WithAid(aid)
	fa, fb := seedFlock(t, st), seedFlock(t, st)
	runID := seedRun(t, st, fa, "m")
	author, other := seedPlayer(t, st, fa, "a", "sre"), seedPlayer(t, st, fb, "b", "sre")

	if _, err := s.CreateDeclaration(ctx, runID, author, api.DeclarationRequest{Kind: api.DeclarationKindFinding, Text: "the DNS is cursed", TargetPlayerId: &other}); err != nil {
		t.Fatal(err)
	}
	if len(aid.kinds) != 1 || aid.kinds[0] != gathering.AidFinding || aid.targets[0] != fb {
		t.Fatalf("shared finding should score toward the other flock: %+v", aid)
	}
	// Untargeted findings and other kinds are not shared aid.
	_, _ = s.CreateDeclaration(ctx, runID, author, api.DeclarationRequest{Kind: api.DeclarationKindFinding, Text: "just noting"})
	_, _ = s.CreateDeclaration(ctx, runID, author, api.DeclarationRequest{Kind: api.DeclarationKindDeduction, Text: "x", TargetPlayerId: &other})
	if len(aid.kinds) != 1 {
		t.Fatalf("only targeted findings count: %+v", aid)
	}
}
