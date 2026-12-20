package gathering

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

// markOnce records key in the kv store and reports whether this call was the
// first to do so. It makes debrief settlement and shared-fate awards idempotent.
func (s *Service) markOnce(ctx context.Context, key string) bool {
	if _, err := s.st.Q.GetKV(ctx, key); err == nil {
		return false
	}
	return s.st.Q.SetKV(ctx, storegen.SetKVParams{
		Key: key, Value: "1", UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}) == nil
}
