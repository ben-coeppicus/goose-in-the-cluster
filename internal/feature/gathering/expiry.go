package gathering

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// honkLapsed reports whether an open honk passed its expiry.
func honkLapsed(h storegen.Honk, now time.Time) bool {
	if h.Status != string(api.HonkStatusOpen) || h.ExpiresAt == nil {
		return false
	}
	return now.After(timex.Parse(*h.ExpiresAt))
}

// ExpireHonks marks open honks past their expiry as expired and returns how
// many lapsed. Unanswered honks feed the debrief's ignored-aid settlement.
func (s *Service) ExpireHonks(ctx context.Context) (int, error) {
	open, err := s.st.Q.ListOpenHonks(ctx)
	if err != nil {
		return 0, apperr.Wrap(err)
	}
	now, n := time.Now(), 0
	for _, h := range open {
		if honkLapsed(h, now) {
			if err := s.st.Q.ExpireHonk(ctx, h.ID); err != nil {
				return n, apperr.Wrap(err)
			}
			n++
		}
	}
	return n, nil
}
