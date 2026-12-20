// Package runclock is the run's pause-aware clock. Tiers, escalation, budget
// refills and phase timers all read it, so a paused run does not age.
package runclock

import (
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
)

// ActiveElapsed is how long a run has actually been played at now: wall time
// since it started minus every pause, including one still in progress.
func ActiveElapsed(run storegen.Run, now time.Time) time.Duration {
	elapsed := now.Sub(timex.Parse(run.StartedAt))
	elapsed -= time.Duration(run.PausedSeconds) * time.Second
	if run.Paused != 0 && run.PausedAt != nil {
		elapsed -= now.Sub(timex.Parse(*run.PausedAt))
	}
	return max(elapsed, 0)
}

// PlayNow maps wall time onto the run's play timeline (start + active time),
// a clock that stands still while the run is paused.
func PlayNow(run storegen.Run, now time.Time) time.Time {
	return timex.Parse(run.StartedAt).Add(ActiveElapsed(run, now))
}
