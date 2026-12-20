package campaigns

import (
	"context"
	"time"
)

// reconcileInterval is how often finished campaign days are folded into the arc.
const reconcileInterval = 10 * time.Second

// Reconcile records every finished campaign day (debrief or ended) into the
// arc's memory. Each run is recorded once.
func (s *Service) Reconcile(ctx context.Context) error {
	for _, phase := range []string{"debrief", "ended"} {
		runs, err := s.st.Q.ListRunsByPhase(ctx, phase)
		if err != nil {
			return err
		}
		for _, r := range runs {
			if r.CampaignSlug == nil {
				continue
			}
			if _, _, err := s.RecordChapterResult(ctx, r.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// Start implements manager.Runnable: it reconciles until ctx is cancelled.
func (s *Service) Start(ctx context.Context) error {
	t := time.NewTicker(reconcileInterval)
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
