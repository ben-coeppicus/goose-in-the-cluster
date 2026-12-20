package story

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func nowStr() string { return time.Now().UTC().Format(time.RFC3339) }

// fixture builds a director over a fresh store with one run in the adventure
// phase and its module's beats materialized.
func fixture(t *testing.T, m module.Module) (*Director, *store.Store, storegen.Run) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	d := New(st, testutil.NewBus(st))
	ctx := context.Background()
	flock := ids.New()
	if _, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{ID: flock, Name: "f", HomeNamespaces: "[]", CreatedAt: nowStr()}); err != nil {
		t.Fatalf("flock: %v", err)
	}
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flock, ModuleSlug: m.Slug, ModuleTitle: "T", Frame: "coop",
		Phase: "adventure", StartedAt: nowStr(), Settings: "{}", Chaos: jsonx.ToString(api.ChaosState{Tier: 1, DirectorMode: api.ChaosStateDirectorModeAdaptive}),
		DirectorState: "{}", NarratorMood: "calm", Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if err := d.InitBeats(ctx, run.ID, m); err != nil {
		t.Fatalf("beats: %v", err)
	}
	return d, st, run
}

func reload(t *testing.T, st *store.Store, id string) storegen.Run {
	t.Helper()
	r, err := st.Q.GetRun(context.Background(), id)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	return r
}

func addAlert(t *testing.T, st *store.Store, runID, incident, layer string, contained bool) storegen.ChaosAlert {
	t.Helper()
	a, err := st.Q.CreateChaosAlert(context.Background(), storegen.CreateChaosAlertParams{
		ID: ids.New(), RunID: runID, IncidentID: incident, Layer: layer, Severity: "low",
		Title: incident, Status: "active", FiredAt: nowStr(),
	})
	if err != nil {
		t.Fatalf("alert: %v", err)
	}
	if contained {
		containAlert(t, st, a.ID)
	}
	return a
}

func containAlert(t *testing.T, st *store.Store, id string) {
	t.Helper()
	ts := nowStr()
	if err := st.Q.ContainChaosAlert(context.Background(), storegen.ContainChaosAlertParams{ContainedAt: &ts, ID: id}); err != nil {
		t.Fatalf("contain: %v", err)
	}
}

func packOf(in ...pkgchaos.Incident) PackResolver {
	return func(context.Context, string) (pkgchaos.Pack, error) { return pkgchaos.Pack{Incidents: in}, nil }
}

// eventsOf returns the persisted events of a type, oldest first.
func eventsOf(t *testing.T, st *store.Store, typ string) []storegen.Event {
	t.Helper()
	rows, err := st.Q.ListEventsByType(context.Background(), storegen.ListEventsByTypeParams{Type: typ, Limit: 100})
	if err != nil {
		t.Fatalf("events: %v", err)
	}
	return rows
}
