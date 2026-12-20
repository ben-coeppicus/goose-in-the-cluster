package testutil

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// SeedFlock creates a flock owning the given home namespaces.
func SeedFlock(t *testing.T, st *store.Store, name string, namespaces ...string) storegen.Flock {
	t.Helper()
	if namespaces == nil {
		namespaces = []string{}
	}
	f, err := st.Q.CreateFlock(context.Background(), storegen.CreateFlockParams{
		ID: ids.New(), Name: name, HomeNamespaces: jsonx.ToString(namespaces), CreatedAt: now(),
	})
	if err != nil {
		t.Fatalf("seed flock %s: %v", name, err)
	}
	return f
}

// SeedPlayer creates a player with a role, optionally seated in a flock.
func SeedPlayer(t *testing.T, st *store.Store, name, role, flockID string) storegen.Player {
	t.Helper()
	var fp *string
	if flockID != "" {
		fp = &flockID
	}
	p, err := st.Q.CreatePlayer(context.Background(), storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: name, Role: role, FlockID: fp, Language: "en",
		JoinedAt: now(), LastSeenAt: now(),
	})
	if err != nil {
		t.Fatalf("seed player %s: %v", name, err)
	}
	return p
}

// SeedRun creates a run for the flock in the given frame and phase, marks it
// the flock's active run and seats the listed players in it.
func SeedRun(t *testing.T, st *store.Store, flockID, frame, phase string, players ...storegen.Player) storegen.Run {
	t.Helper()
	ctx := context.Background()
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flockID, ModuleSlug: "m", ModuleTitle: "M", Frame: frame, Phase: phase,
		StartedAt: now(), Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "[]", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatalf("seed run: %v", err)
	}
	if err := st.Q.SetFlockActiveRun(ctx, storegen.SetFlockActiveRunParams{ActiveRunID: &run.ID, ID: flockID}); err != nil {
		t.Fatalf("activate run: %v", err)
	}
	for _, p := range players {
		if err := st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{RunID: run.ID, PlayerID: p.ID, Role: p.Role}); err != nil {
			t.Fatalf("seat player: %v", err)
		}
	}
	return run
}

// Raw returns a player's raw score for a dimension in a run (0 if unset).
func Raw(t *testing.T, st *store.Store, runID, playerID, dimension string) float64 {
	t.Helper()
	rows, err := st.Q.ListScoresByPlayer(context.Background(), storegen.ListScoresByPlayerParams{RunID: runID, PlayerID: playerID})
	if err != nil {
		t.Fatalf("list scores: %v", err)
	}
	for _, r := range rows {
		if r.Dimension == dimension {
			return r.Raw
		}
	}
	return 0
}
