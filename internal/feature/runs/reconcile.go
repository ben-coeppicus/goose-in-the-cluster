package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/trail"
)

// reconcileInterval is how often the run-level rules sweep.
const reconcileInterval = 10 * time.Second

// Reconcile applies the time-driven run rules: a hidden-saboteur run whose
// table reaches the reckoning gets its timed reveal and endgame scoring (FR-27)
// without anyone pressing a button. Resolution is idempotent.
func (s *Service) Reconcile(ctx context.Context) error {
	for _, phase := range []string{"reckoning", "debrief", "ended"} {
		runs, err := s.st.Q.ListRunsByPhase(ctx, phase)
		if err != nil {
			return err
		}
		for _, r := range runs {
			if r.Frame != "saboteur" {
				continue
			}
			if _, gerr := s.st.Q.GetKV(ctx, trail.SaboteurKey(r.ID)); gerr != nil {
				continue
			}
			if _, _, err := s.ResolveEndgame(ctx, r.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// Reconciler returns the run sweeper as a manager.Runnable (Service.Start is
// already "start a run").
func (s *Service) Reconciler() *Reconciler { return &Reconciler{s: s} }

// Reconciler runs Service.Reconcile on an interval.
type Reconciler struct{ s *Service }

// Start implements manager.Runnable: it reconciles until ctx is cancelled.
func (r *Reconciler) Start(ctx context.Context) error {
	t := time.NewTicker(reconcileInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			_ = r.s.Reconcile(ctx)
		}
	}
}
