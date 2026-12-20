package story

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestCreateAndListDeclaration(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := seedFlock(t, st)
	runID := seedRun(t, st, flock, "test-module")
	player := seedPlayer(t, st, flock, "Ada", "intern")
	joinRun(t, st, runID, player, "intern")

	ev := []string{"log-line-1"}
	decl, err := s.CreateDeclaration(ctx, runID, player, api.DeclarationRequest{
		Kind: api.DeclarationKindFinding, Text: "the ingress pod is crashlooping", Evidence: &ev,
	})
	if err != nil {
		t.Fatalf("create declaration: %v", err)
	}
	if decl.Kind != api.DeclarationKindFinding || decl.PlayerId != player || decl.RunId != runID {
		t.Fatalf("bad declaration identity: %+v", decl)
	}
	if decl.Text != "the ingress pod is crashlooping" {
		t.Fatalf("declaration lost text: %+v", decl)
	}
	if decl.Evidence == nil || (*decl.Evidence)[0] != "log-line-1" {
		t.Fatalf("declaration lost evidence: %+v", decl.Evidence)
	}
	if decl.Status != api.ActedUpon || decl.Response == nil {
		t.Fatalf("expected acted-upon with narrator response: %+v", decl)
	}
	if got := eventCount(t, st, "declaration.new"); got != 1 {
		t.Fatalf("expected 1 declaration.new event, got %d", got)
	}

	list, err := s.ListDeclarations(ctx, runID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list declarations: %v len=%d", err, len(list))
	}
	if list[0].Id != decl.Id {
		t.Fatalf("list returned different declaration: %+v", list[0])
	}

	// Invalid kind and over-long text are rejected.
	_, err = s.CreateDeclaration(ctx, runID, player, api.DeclarationRequest{Kind: "bogus", Text: "x"})
	wantCode(t, err, apperr.CodeInvalidRequest)
	_, err = s.CreateDeclaration(ctx, runID, player, api.DeclarationRequest{
		Kind: api.DeclarationKindFinding, Text: strings.Repeat("a", 4001),
	})
	wantCode(t, err, apperr.CodeInvalidRequest)
}
