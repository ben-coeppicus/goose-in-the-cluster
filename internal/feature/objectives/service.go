package objectives

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service projects the live objective tracker, filtering secrets per principal.
type Service struct {
	st *store.Store
}

// New builds the objectives service.
func New(st *store.Store) *Service { return &Service{st: st} }

// List returns the run's objectives with live progress. Secret objectives are
// included only for the owning player or the host.
func (s *Service) List(ctx context.Context, runID string, p httpx.Principal) ([]api.Objective, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return nil, apperr.NotFound("run-not-found", "no such run")
	}
	rows, err := s.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Objective, 0, len(rows))
	for _, o := range rows {
		if o.Secret != 0 && !canSeeSecret(p, o) {
			continue
		}
		out = append(out, objective(o))
	}
	return out, nil
}

// Get returns one objective with its monitoring evidence. A secret objective
// the principal may not see is reported as not found (no existence leak).
func (s *Service) Get(ctx context.Context, runID, objectiveID string, p httpx.Principal) (api.Objective, error) {
	o, err := s.st.Q.GetObjective(ctx, objectiveID)
	if err != nil || o.RunID != runID {
		return api.Objective{}, apperr.NotFound("objective-not-found", "no such objective")
	}
	if o.Secret != 0 && !canSeeSecret(p, o) {
		return api.Objective{}, apperr.NotFound("objective-not-found", "no such objective")
	}
	return objective(o), nil
}

// canSeeSecret mirrors the run projection: host sees all secrets, a player
// sees only the secret assigned to them.
func canSeeSecret(p httpx.Principal, o storegen.Objective) bool {
	if p.IsHost() {
		return true
	}
	return o.AssigneePlayerID != nil && *o.AssigneePlayerID == p.PlayerID
}
