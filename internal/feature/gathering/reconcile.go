package gathering

import (
	"context"
	"time"
)

// ReconcileInterval is how often the gathering reconciler sweeps.
const ReconcileInterval = 10 * time.Second

// Reconcile runs one sweep of the time-driven gathering rules: lapse stale
// honks, pay shared-fate objectives the whole cluster verified, and settle the
// debrief teamwork of co-op runs that have finished. Each step is idempotent.
func (s *Service) Reconcile(ctx context.Context) error {
	if _, err := s.ExpireHonks(ctx); err != nil {
		return err
	}
	if _, err := s.SettleSharedFate(ctx); err != nil {
		return err
	}
	for _, phase := range []string{"debrief", "ended"} {
		runs, err := s.st.Q.ListRunsByPhase(ctx, phase)
		if err != nil {
			return err
		}
		for _, run := range runs {
			if _, err := s.SettleDebrief(ctx, run.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// Start implements manager.Runnable: it reconciles until ctx is cancelled.
func (s *Service) Start(ctx context.Context) error {
	t := time.NewTicker(ReconcileInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			_ = s.Reconcile(ctx)
		}
	}
}
