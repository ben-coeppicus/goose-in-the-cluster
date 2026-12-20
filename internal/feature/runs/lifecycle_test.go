package runs

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
)

// Pausing records when the pause began; resuming folds it into the run's
// accumulated paused seconds so time budgets can exclude it.
func TestPauseResumeAccumulatesPausedTime(t *testing.T) {
	s, st := populateSvc(t)
	ctx := context.Background()
	flock := testutil.SeedFlock(t, st, "f")
	run := testutil.SeedRun(t, st, flock.ID, "coop", "adventure")

	if err := s.Pause(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	row, _ := st.Q.GetRun(ctx, run.ID)
	if row.Paused != 1 || row.PausedAt == nil {
		t.Fatalf("pause not recorded: %+v", row)
	}
	// Pretend the pause started 90s ago, and a double-pause must not reset it.
	past := timex.Format(time.Now().Add(-90 * time.Second))
	_ = st.Q.SetRunPauseClock(ctx, storegen.SetRunPauseClockParams{Paused: 1, PausedAt: &past, PausedSeconds: 10, ID: run.ID})
	if err := s.Pause(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Resume(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	row, _ = st.Q.GetRun(ctx, run.ID)
	if row.Paused != 0 || row.PausedAt != nil || row.PausedSeconds < 99 || row.PausedSeconds > 102 {
		t.Fatalf("resume should fold 10s + ~90s: %+v", row)
	}
}
