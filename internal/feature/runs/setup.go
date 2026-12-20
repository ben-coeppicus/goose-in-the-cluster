package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/dbx"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func (s *Service) initObjectives(ctx context.Context, runID string, m module.Module) error {
	for _, o := range m.Objectives {
		scope := o.Scope
		if scope == "" {
			scope = "flock"
		}
		if _, err := s.st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
			ID: o.ID, RunID: runID, Title: o.Title, Description: o.Description,
			Verb: o.Verb, Verification: o.Verification, State: "pending", Progress: 0,
			Weight: o.Weight, Scope: scope, AssignedRoleIds: jsonx.ToString(o.RoleIDs),
			Concepts: jsonx.ToString(o.Concepts), Secret: dbx.BoolInt[int64](o.Secret),
			CheckSpec: jsonx.ToString(o.Check),
		}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}

func (s *Service) seedPlayers(ctx context.Context, runID, flockID, hostPlayerID string, m module.Module, solo bool) error {
	members, err := s.st.Q.ListPlayersByFlock(ctx, &flockID)
	if err != nil {
		return apperr.Wrap(err)
	}
	if solo && hostPlayerID != "" {
		members = nil
		if pl, perr := s.st.Q.GetPlayer(ctx, hostPlayerID); perr == nil {
			members = append(members, pl)
		}
	}
	roles := m.RecommendedRoles
	for i, pl := range members {
		role := pl.Role
		if len(roles) > 0 && (role == "intern" || role == "") {
			role = roles[i%len(roles)]
			_ = s.st.Q.SetPlayerRole(ctx, storegen.SetPlayerRoleParams{Role: role, ID: pl.ID})
		}
		if err := s.st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{
			RunID: runID, PlayerID: pl.ID, Role: role,
		}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}

func (s *Service) resolveFlock(ctx context.Context, flockID *string) (string, error) {
	if flockID != nil && *flockID != "" {
		if _, err := s.st.Q.GetFlock(ctx, *flockID); err != nil {
			return "", apperr.NotFound("flock-not-found", "no such flock")
		}
		return *flockID, nil
	}
	// Default flock: the first one, or create it.
	flocks, err := s.st.Q.ListFlocks(ctx)
	if err != nil {
		return "", apperr.Wrap(err)
	}
	if len(flocks) > 0 {
		return flocks[0].ID, nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	f, err := s.st.Q.CreateFlock(ctx, storegen.CreateFlockParams{
		ID: ids.New(), Name: "Default flock", HomeNamespaces: "[]", CreatedAt: now,
	})
	if err != nil {
		return "", apperr.Wrap(err)
	}
	return f.ID, nil
}

func (s *Service) playerCount(ctx context.Context, runID string) int {
	rp, err := s.st.Q.ListRunPlayers(ctx, runID)
	if err != nil {
		return 0
	}
	return len(rp)
}

func (s *Service) canSeeSecret(p httpx.Principal, o storegen.Objective) bool {
	if p.IsHost() {
		return true
	}
	return o.AssigneePlayerID != nil && *o.AssigneePlayerID == p.PlayerID
}
