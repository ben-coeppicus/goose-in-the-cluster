package scenario

import (
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
)

// activeElapsed is how long a run has actually been played at now: wall time
// since it started minus every pause, including one still in progress.
func activeElapsed(run storegen.Run, now time.Time) time.Duration {
	elapsed := now.Sub(timex.Parse(run.StartedAt))
	elapsed -= time.Duration(run.PausedSeconds) * time.Second
	if run.Paused != 0 && run.PausedAt != nil {
		elapsed -= now.Sub(timex.Parse(*run.PausedAt))
	}
	return max(elapsed, 0)
}
