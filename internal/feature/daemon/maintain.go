package daemon

import (
	"context"
	"time"
)

const (
	defaultMaintenance = time.Minute
	refreshLead        = 10 * time.Minute
	mergeEvery         = 5 // maintenance ticks between progression merges
)

// maintain refreshes the token ahead of expiry and periodically merges
// session progression into the local profile so it survives teardown.
func (s *Sessions) maintain(ctx context.Context, a *attached) {
	iv := s.d.MaintenanceInterval
	if iv < 0 {
		return
	}
	if iv == 0 {
		iv = defaultMaintenance
	}
	t := time.NewTicker(iv)
	defer t.Stop()
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s.mu.Lock()
		exp := a.expiresAt
		s.mu.Unlock()
		if !exp.IsZero() && time.Until(exp) < refreshLead {
			if _, err := s.RefreshToken(ctx); err != nil {
				s.log.Warn("token refresh", "err", err)
			}
		}
		if n%mergeEvery == 0 {
			if err := s.mergeSession(ctx, a.client); err != nil {
				s.log.Debug("periodic progression merge", "err", err)
			}
		}
	}
}
