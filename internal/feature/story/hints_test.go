package story

import (
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func TestRequestHintRecordsUsage(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := seedFlock(t, st)
	runID := seedRun(t, st, flock, "test-module")
	player := seedPlayer(t, st, flock, "Ada", "intern")
	joinRun(t, st, runID, player, "intern")

	// First hint defaults to level 1 and records usage (FR-51).
	h1, err := s.RequestHint(ctx, runID, player, api.HintRequest{})
	if err != nil {
		t.Fatalf("request hint: %v", err)
	}
	if h1.Level != 1 || h1.Text == "" {
		t.Fatalf("expected level-1 hint with text: %+v", h1)
	}
	// Next unused level advances to 2.
	h2, err := s.RequestHint(ctx, runID, player, api.HintRequest{})
	if err != nil || h2.Level != 2 {
		t.Fatalf("expected level-2 hint: %v %+v", err, h2)
	}
	rp, err := st.Q.ListRunPlayers(ctx, runID)
	if err != nil || len(rp) != 1 || rp[0].HintsUsed != 2 {
		t.Fatalf("expected hints_used=2: %v %+v", err, rp)
	}
	if got := eventCount(t, st, "hint.available"); got != 2 {
		t.Fatalf("expected 2 hint.available events, got %d", got)
	}
	// The hint event is player-visible only.
	rows, _ := st.Q.ListEventsByType(ctx, storegen.ListEventsByTypeParams{Type: "hint.available", Limit: 10})
	if rows[0].Visibility != "player" || rows[0].PlayerID == nil || *rows[0].PlayerID != player {
		t.Fatalf("hint event not player-scoped: %+v", rows[0])
	}

	// Out-of-range level is rejected.
	bad := 4
	_, err = s.RequestHint(ctx, runID, player, api.HintRequest{Level: &bad})
	wantCode(t, err, apperr.CodeInvalidRequest)

	// Player sees their own hints; host sees all.
	other := seedPlayer(t, st, flock, "Bo", "intern")
	joinRun(t, st, runID, other, "intern")
	mine, err := s.ListHints(ctx, runID, httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: player})
	if err != nil || len(mine) != 2 {
		t.Fatalf("player hints: %v len=%d", err, len(mine))
	}
	all, err := s.ListHints(ctx, runID, httpx.Principal{Kind: api.PrincipalHost})
	if err != nil || len(all) != 2 {
		t.Fatalf("host hints: %v len=%d", err, len(all))
	}
	none, err := s.ListHints(ctx, runID, httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: other})
	if err != nil || len(none) != 0 {
		t.Fatalf("other player should see no hints: %v len=%d", err, len(none))
	}
}

func TestRequestHintFromModuleContent(t *testing.T) {
	s, st, ctx := newSvc(t)
	s.WithContent(content.New(st))
	flock := seedFlock(t, st)
	m := module.Module{
		Slug: "hint-module", Title: "Hint Module",
		Objectives: []module.Objective{{
			ID: "obj-1", Title: "Fix the pod", Verb: "fix", Verification: "monitoring",
			Hints: []string{"nudge one", "nudge two", "nudge three"},
		}},
	}
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: "test", RepoUrl: "https://example.test/repo", Kind: "community", State: "synced",
	}); err != nil {
		t.Fatalf("seed content source: %v", err)
	}
	if err := st.Q.UpsertModule(ctx, storegen.UpsertModuleParams{
		Slug: "hint-module", SourceID: "test", Title: "Hint Module", CompanySlug: "co",
		LengthBand: "short", Doc: jsonx.ToString(m), UpdatedAt: now(),
	}); err != nil {
		t.Fatalf("seed module: %v", err)
	}
	runID := seedRun(t, st, flock, "hint-module")
	player := seedPlayer(t, st, flock, "Ada", "intern")
	joinRun(t, st, runID, player, "intern")

	obj := "obj-1"
	level := 2
	h, err := s.RequestHint(ctx, runID, player, api.HintRequest{ObjectiveId: &obj, Level: &level})
	if err != nil {
		t.Fatalf("request hint: %v", err)
	}
	if h.Text != "nudge two" || h.ObjectiveId == nil || *h.ObjectiveId != obj {
		t.Fatalf("expected authored level-2 hint: %+v", h)
	}
}
