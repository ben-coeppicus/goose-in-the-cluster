package chaos

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
)

// agedRun rewinds a run's start by wall minutes and records pausedSeconds of
// accumulated pause.
func agedRun(t *testing.T, id string, ctx context.Context, st interface {
	GetRun(context.Context, string) (storegen.Run, error)
}, wall time.Duration, pausedSeconds int64) storegen.Run {
	t.Helper()
	run, err := st.GetRun(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	run.StartedAt = timex.Format(time.Now().Add(-wall))
	run.PausedSeconds = pausedSeconds
	return run
}

// Paused time must not advance tiers: 10 wall minutes with 6 paused is 4
// played, below the tier-2 threshold of 8.
func TestTickTierIgnoresPausedTime(t *testing.T) {
	e, st, m, id := newEngine(t)
	ctx := context.Background()
	m.Chaos.TierThresholds = map[int]int{2: 8}
	m.Chaos.DirectorMode = "scripted"

	run := agedRun(t, id, ctx, st.Q, 10*time.Minute, 6*60)
	if err := e.Tick(ctx, run, m, 0.5); err != nil {
		t.Fatal(err)
	}
	got, _ := st.Q.GetRun(ctx, id)
	var cs struct{ Tier int }
	_ = jsonx.Unmarshal(got.Chaos, &cs)
	if cs.Tier != 1 {
		t.Fatalf("tier advanced while paused time was counted: %d", cs.Tier)
	}

	run = agedRun(t, id, ctx, st.Q, 10*time.Minute, 0) // same wall time, never paused
	if err := e.Tick(ctx, run, m, 0.5); err != nil {
		t.Fatal(err)
	}
	got, _ = st.Q.GetRun(ctx, id)
	_ = jsonx.Unmarshal(got.Chaos, &cs)
	if cs.Tier != 2 {
		t.Fatalf("control: unpaused run should reach tier 2, got %d", cs.Tier)
	}
}

// Budget refills only for played minutes.
func TestTickBudgetRefillIgnoresPausedTime(t *testing.T) {
	e, st, m, id := newEngine(t)
	ctx := context.Background()
	m.Chaos.DirectorMode = "scripted"
	ds := DirectorState{Budget: 0, MaxBudget: 100, LastRegenAt: time.Now().UTC().Add(-10 * time.Minute)}
	run := agedRun(t, id, ctx, st.Q, 10*time.Minute, 8*60) // 2 minutes played
	run.DirectorState = jsonx.ToString(ds)
	if err := e.Tick(ctx, run, m, 0.5); err != nil {
		t.Fatal(err)
	}
	got, _ := st.Q.GetRun(ctx, id)
	var after DirectorState
	_ = jsonx.Unmarshal(got.DirectorState, &after)
	if after.Budget > 2*m.Chaos.RegenPerMinute+m.Chaos.RegenPerMinute {
		t.Fatalf("refill counted paused minutes: budget %d", after.Budget)
	}
	if after.Budget == 0 {
		t.Fatal("played minutes should still refill")
	}
}
