package scenario

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// TimePressure 90 → a 30 minute budget.
func budgetModule() module.Module {
	return module.Module{DifficultyKnobs: module.DifficultyKnobs{TimePressure: 90}}
}

func TestTimeBudgetExcludesPausedTime(t *testing.T) {
	e := &Engine{}
	now := time.Now().UTC()
	started := timex.Format(now.Add(-40 * time.Minute))

	if !e.timeBudgetElapsed(storegen.Run{StartedAt: started}, budgetModule()) {
		t.Fatal("40 unpaused minutes exceed the 30 minute budget")
	}
	// 20 of those minutes were spent paused in earlier pauses.
	earlier := storegen.Run{StartedAt: started, PausedSeconds: 20 * 60}
	if e.timeBudgetElapsed(earlier, budgetModule()) {
		t.Error("accumulated pauses must not count against the budget")
	}
	// A pause still in progress (started 15 minutes ago) is excluded too.
	pausedAt := timex.Format(now.Add(-15 * time.Minute))
	current := storegen.Run{StartedAt: started, Paused: 1, PausedAt: &pausedAt, PausedSeconds: 5 * 60}
	if e.timeBudgetElapsed(current, budgetModule()) {
		t.Error("an in-progress pause must not count against the budget")
	}
}
