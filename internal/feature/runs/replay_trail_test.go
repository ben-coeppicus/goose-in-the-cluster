package runs

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestSyncTrailIsIdempotentAndAttributed(t *testing.T) {
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	flock := ids.New()
	if _, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{ID: flock, Name: "f", HomeNamespaces: "[]", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flock, ModuleSlug: "m", ModuleTitle: "M", Frame: "coop", Phase: "adventure",
		StartedAt: now, Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus(st)
	svc := &Service{st: st, bus: bus}
	player := ids.New()
	pub := func(typ, actor string, payload any) {
		t.Helper()
		if _, err := bus.Publish(ctx, events.Input{Type: typ, RunID: run.ID, Actor: actor, Payload: payload}); err != nil {
			t.Fatal(err)
		}
	}
	pub("chaos.incident", "goose", api.ChaosIncidentPayload{IncidentId: "x", Layer: "workload", Title: "Scale to zero", Severity: "high"})
	pub("cluster.vitals", "system", map[string]any{"cpu": 1})
	pub("objective.verified", "system", api.ObjectiveVerifiedPayload{ObjectiveId: "rotate"})

	if n, err := svc.SyncTrail(ctx, run.ID); err != nil || n != 2 {
		t.Fatalf("first sync: %d %v", n, err)
	}
	if n, _ := svc.SyncTrail(ctx, run.ID); n != 0 {
		t.Fatalf("second sync must add nothing, added %d", n)
	}
	pub("ability.activated", player, api.AbilityActivatedPayload{AbilityId: "freeze", Kind: "intervention"})
	if n, _ := svc.SyncTrail(ctx, run.ID); n != 1 {
		t.Fatalf("new event not synced: %d", n)
	}
	// A restarted operator rebuilds its cursor from the trail without duplicating.
	trailCursors.Delete(run.ID)
	if n, _ := svc.SyncTrail(ctx, run.ID); n != 0 {
		t.Fatalf("restart duplicated %d entries", n)
	}

	rows, _ := st.Q.ListTrailEntries(ctx, storegen.ListTrailEntriesParams{RunID: run.ID, Limit: 50})
	if len(rows) != 3 {
		t.Fatalf("want 3 trail entries, got %d", len(rows))
	}
	if rows[0].ActorPlayerID != nil || rows[0].Action != "The goose struck: Scale to zero" {
		t.Errorf("goose entry: %+v", rows[0])
	}
	if rows[2].ActorPlayerID == nil || *rows[2].ActorPlayerID != player {
		t.Errorf("player action must carry its actor: %+v", rows[2])
	}
}
