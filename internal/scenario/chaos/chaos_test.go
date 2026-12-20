package chaos

import (
	"context"
	"testing"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func testPack() pkgchaos.Pack {
	return pkgchaos.Pack{Slug: "p", Incidents: []pkgchaos.Incident{
		{ID: "lie", Layer: "misinformation", Cost: 10, Title: "False log", Effect: pkgchaos.Effect{Kind: "falseLog"}},
		{ID: "dns", Layer: "infrastructure", Cost: 10, Title: "DNS", Effect: pkgchaos.Effect{Kind: "dnsTrouble"}},
	}}
}

func newEngine(t *testing.T) (*Engine, *store.Store, module.Module, string) {
	t.Helper()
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
		Modifiers: `{"chaosSeed":3}`, ChaosPacks: `["p"]`, StoryCursor: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	e := New(fake.NewClientBuilder().Build(), st, events.NewBus(st), func(context.Context, string) (pkgchaos.Pack, error) {
		return testPack(), nil
	})
	m := module.Module{Chaos: module.Chaos{Budget: 30, RegenPerMinute: 2, Packs: []string{"p"}, DirectorMode: "adaptive"}}
	if err := e.Init(ctx, run.ID, m); err != nil {
		t.Fatal(err)
	}
	return e, st, m, run.ID
}

func TestTickSpendsBudgetAndRespectsCadence(t *testing.T) {
	e, st, m, id := newEngine(t)
	ctx := context.Background()
	run, _ := st.Q.GetRun(ctx, id)
	if err := e.Tick(ctx, run, m, 0.5); err != nil {
		t.Fatal(err)
	}
	run, _ = st.Q.GetRun(ctx, id)
	var ds DirectorState
	_ = jsonx.Unmarshal(run.DirectorState, &ds)
	if ds.FiredCount != 1 || ds.Budget != 20 || len(ds.FiredIDs) != 1 {
		t.Fatalf("first tick should fire one incident for 10: %+v", ds)
	}
	if err := e.Tick(ctx, run, m, 0.5); err != nil { // within cadence: nothing fires
		t.Fatal(err)
	}
	run, _ = st.Q.GetRun(ctx, id)
	_ = jsonx.Unmarshal(run.DirectorState, &ds)
	if ds.FiredCount != 1 {
		t.Fatalf("cadence violated: %+v", ds)
	}
	alerts, _ := st.Q.ListChaosAlerts(ctx, id)
	if len(alerts) != 1 {
		t.Fatalf("alert not recorded: %d", len(alerts))
	}
}

func TestTuneTierSurvivesTicksAndPausedRunsStayQuiet(t *testing.T) {
	e, st, m, id := newEngine(t)
	ctx := context.Background()
	four := 4
	if err := e.Tune(ctx, id, &four, nil, nil); err != nil {
		t.Fatal(err)
	}
	run, _ := st.Q.GetRun(ctx, id)
	if err := e.Tick(ctx, run, m, 0.5); err != nil {
		t.Fatal(err)
	}
	run, _ = st.Q.GetRun(ctx, id)
	var cs struct{ Tier int }
	_ = jsonx.Unmarshal(run.Chaos, &cs)
	if cs.Tier != 4 {
		t.Fatalf("host tier override lost on tick: %d", cs.Tier)
	}
	run.Paused = 1
	before := run.DirectorState
	if err := e.Tick(ctx, run, m, 0.5); err != nil {
		t.Fatal(err)
	}
	after, _ := st.Q.GetRun(ctx, id)
	if after.DirectorState != before {
		t.Error("paused run must not change chaos state")
	}
}

// A module only plays in the namespaces it stages: an adaptive pick must never
// offer another module's incident (it would deduct budget for nothing).
func TestIncidentsAreFilteredToTheModulesNamespaces(t *testing.T) {
	pack := pkgchaos.Pack{Slug: "p", Incidents: []pkgchaos.Incident{
		{ID: "mine", Layer: "workload", Cost: 5, Effect: pkgchaos.Effect{Kind: "deletePod", Params: map[string]string{"namespace": "featherworks", "name": "x"}}},
		{ID: "theirs", Layer: "workload", Cost: 5, Effect: pkgchaos.Effect{Kind: "deletePod", Params: map[string]string{"namespace": "honkart", "name": "y"}}},
		{ID: "generic", Layer: "misinformation", Cost: 5, Effect: pkgchaos.Effect{Kind: "falseLog"}},
	}}
	e := New(fake.NewClientBuilder().Build(), nil, nil, func(context.Context, string) (pkgchaos.Pack, error) { return pack, nil })
	m := module.Module{Staging: module.Staging{Namespaces: []string{"featherworks"}}, Chaos: module.Chaos{Packs: []string{"p"}}}
	var got []string
	for _, in := range e.incidents(context.Background(), m) {
		got = append(got, in.ID)
	}
	if len(got) != 2 || got[0] != "mine" || got[1] != "generic" {
		t.Fatalf("want [mine generic], got %v", got)
	}
}
