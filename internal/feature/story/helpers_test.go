package story

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	scenarioStory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
)

func newSvc(t *testing.T) (*Service, *store.Store, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	return New(st, bus, scenarioStory.New(st, bus)), st, context.Background()
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func seedFlock(t *testing.T, st *store.Store) string {
	t.Helper()
	id := ids.New()
	if _, err := st.Q.CreateFlock(context.Background(), storegen.CreateFlockParams{
		ID: id, Name: "test flock", HomeNamespaces: "[]", CreatedAt: now(),
	}); err != nil {
		t.Fatalf("create flock: %v", err)
	}
	return id
}

func seedRun(t *testing.T, st *store.Store, flockID, moduleSlug string) string {
	t.Helper()
	run, err := st.Q.CreateRun(context.Background(), storegen.CreateRunParams{
		ID: ids.New(), FlockID: flockID, ModuleSlug: moduleSlug, ModuleTitle: "Test Module",
		Frame: "coop", Phase: "adventure", StartedAt: now(), Solo: 0,
		Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	return run.ID
}

func seedPlayer(t *testing.T, st *store.Store, flockID, name, role string) string {
	t.Helper()
	pl, err := st.Q.CreatePlayer(context.Background(), storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: name, Role: role, FlockID: &flockID,
		Appearance: "", Language: "en", JoinedAt: now(), LastSeenAt: now(),
	})
	if err != nil {
		t.Fatalf("create player: %v", err)
	}
	return pl.ID
}

func joinRun(t *testing.T, st *store.Store, runID, playerID, role string) {
	t.Helper()
	if err := st.Q.AddRunPlayer(context.Background(), storegen.AddRunPlayerParams{
		RunID: runID, PlayerID: playerID, Role: role,
	}); err != nil {
		t.Fatalf("add run player: %v", err)
	}
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", code)
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		t.Fatalf("expected *apperr.Error, got %T: %v", err, err)
	}
	if ae.Code != code {
		t.Fatalf("expected code %q, got %q (%v)", code, ae.Code, err)
	}
}

func eventCount(t *testing.T, st *store.Store, eventType string) int {
	t.Helper()
	rows, err := st.Q.ListEventsByType(context.Background(), storegen.ListEventsByTypeParams{
		Type: eventType, Limit: 100,
	})
	if err != nil {
		t.Fatalf("list events %s: %v", eventType, err)
	}
	return len(rows)
}
