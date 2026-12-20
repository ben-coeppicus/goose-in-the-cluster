package scenario

import (
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/runclock"
)

// activeElapsed is how long a run has actually been played at now: wall time
// since it started minus every pause, including one still in progress.
func activeElapsed(run storegen.Run, now time.Time) time.Duration {
	return runclock.ActiveElapsed(run, now)
}
