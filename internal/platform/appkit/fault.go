package appkit

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// SabotageKey is the ConfigMap key the chaos engine's badConfig effect sets.
const SabotageKey = "GOOSE_SABOTAGE"

// Fault reports whether sabotage is active. The flag comes from the
// GOOSE_SABOTAGE env var (read once at start) or from a file of the same
// name in a mounted ConfigMap directory (re-read by Watch).
type Fault struct {
	dir    string
	tick   time.Duration
	active atomic.Bool
}

// Sabotage returns a Fault reading env and, when dir is non-empty, the file
// <dir>/GOOSE_SABOTAGE.
func Sabotage(dir string) *Fault {
	f := &Fault{dir: dir, tick: 5 * time.Second}
	f.refresh()
	return f
}

// Active reports whether sabotage is currently on.
func (f *Fault) Active() bool { return f.active.Load() }

// Watch re-reads the file flag until ctx is cancelled.
func (f *Fault) Watch(ctx context.Context) {
	t := time.NewTicker(f.tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			f.refresh()
		}
	}
}

func (f *Fault) refresh() {
	on := isTrue(os.Getenv(SabotageKey))
	if !on && f.dir != "" {
		if b, err := os.ReadFile(filepath.Join(f.dir, SabotageKey)); err == nil {
			on = isTrue(string(b))
		}
	}
	f.active.Store(on)
}

func isTrue(s string) bool { return strings.EqualFold(strings.TrimSpace(s), "true") }
