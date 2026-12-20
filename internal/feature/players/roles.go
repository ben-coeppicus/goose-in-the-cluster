package players

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// RequestRoleSwap requests a role change.
func (s *Service) RequestRoleSwap(ctx context.Context, playerID string, req api.RoleSwapRequest) (api.RoleRequest, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.RoleRequest{}, apperr.NotFound("player-not-found", "no such player")
	}
	current := row.Role
	rr, err := s.st.Q.CreateRoleRequest(ctx, storegen.CreateRoleRequestParams{
		ID: ids.New(), PlayerID: playerID, CurrentRole: &current,
		RequestedRole: string(req.RequestedRole), Reason: ptr.Deref(req.Reason),
		At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.RoleRequest{}, apperr.Wrap(err)
	}
	return s.projectRoleRequest(ctx, rr), nil
}

// ListRoleRequests returns pending swaps (host).
func (s *Service) ListRoleRequests(ctx context.Context) ([]api.RoleRequest, error) {
	rows, err := s.st.Q.ListRoleRequests(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.RoleRequest, 0, len(rows))
	for _, r := range rows {
		out = append(out, s.projectRoleRequest(ctx, r))
	}
	return out, nil
}

// SetRole assigns a role (host), resolving pending swaps and emitting player.role.
func (s *Service) SetRole(ctx context.Context, playerID string, role api.RoleId) (api.Player, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.Player{}, apperr.NotFound("player-not-found", "no such player")
	}
	if err := s.st.Q.SetPlayerRole(ctx, storegen.SetPlayerRoleParams{Role: string(role), ID: playerID}); err != nil {
		return api.Player{}, apperr.Wrap(err)
	}
	s.GrantAbilitiesForRole(ctx, playerID, string(role))
	// Resolve any pending request for this player.
	if reqs, rerr := s.st.Q.ListPendingRoleRequests(ctx); rerr == nil {
		for _, rq := range reqs {
			if rq.PlayerID == playerID {
				state := "denied"
				if rq.RequestedRole == string(role) {
					state = "approved"
				}
				_ = s.st.Q.ResolveRoleRequest(ctx, storegen.ResolveRoleRequestParams{State: state, ID: rq.ID})
			}
		}
	}
	row.Role = string(role)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "player.role", Actor: playerID,
		Payload: api.PlayerRolePayload{Player: Summary(row), Role: role},
	})
	return ToPlayer(row, s.badges(ctx, playerID)), nil
}

// Kick releases a player's seat (host).
func (s *Service) Kick(ctx context.Context, playerID string) error {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return apperr.NotFound("player-not-found", "no such player")
	}
	_ = s.st.Q.RevokePlayerTokens(ctx, &playerID)
	if err := s.st.Q.DeletePlayer(ctx, playerID); err != nil {
		return apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "player.left", Actor: playerID,
		Payload: api.PlayerLeftPayload{Player: Summary(row)},
	})
	return nil
}

// ListAbilities returns the role-granted abilities + uses left (FR-68).
func (s *Service) ListAbilities(ctx context.Context, playerID string) ([]api.AbilityGrant, error) {
	rows, err := s.st.Q.ListAbilityGrants(ctx, playerID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.AbilityGrant, 0, len(rows))
	for _, r := range rows {
		g := api.AbilityGrant{
			AbilityId: r.AbilityID, Kind: api.AbilityGrantKind(r.Kind), Name: r.Name,
			Description: ptr.OrNil(r.Description),
		}
		if r.UsesLeft != nil {
			u := int(*r.UsesLeft)
			g.UsesLeft = &u
		}
		out = append(out, g)
	}
	return out, nil
}

// GrantAbilitiesForRole grants the role's abilities to a player.
func (s *Service) GrantAbilitiesForRole(ctx context.Context, playerID, roleID string) {
	role, err := s.content.InternalRole(ctx, roleID)
	if err != nil {
		return
	}
	for _, a := range role.Abilities {
		var uses *int64
		if a.Uses > 0 {
			u := int64(a.Uses)
			uses = &u
		}
		_ = s.st.Q.GrantAbility(ctx, storegen.GrantAbilityParams{
			PlayerID: playerID, AbilityID: a.ID, Kind: a.Kind, Name: a.Name,
			Description: a.Description, UsesLeft: uses,
		})
	}
}

func (s *Service) roleAbilities(ctx context.Context, roleID string) []api.RoleAbility {
	role, err := s.content.InternalRole(ctx, roleID)
	if err != nil {
		return []api.RoleAbility{}
	}
	out := make([]api.RoleAbility, 0, len(role.Abilities))
	for _, a := range role.Abilities {
		ra := api.RoleAbility{Kind: api.RoleAbilityKind(a.Kind), Name: a.Name, Description: ptr.OrNil(a.Description)}
		if a.Uses > 0 {
			u := a.Uses
			ra.Uses = &u
		}
		out = append(out, ra)
	}
	return out
}

func (s *Service) projectRoleRequest(ctx context.Context, r storegen.RoleRequest) api.RoleRequest {
	rr := api.RoleRequest{
		Id: r.ID, PlayerId: r.PlayerID, RequestedRole: api.RoleId(r.RequestedRole),
		State: api.RoleRequestState(r.State), At: timex.Parse(r.At), Reason: ptr.OrNil(r.Reason),
		CurrentRole: rolePtr(r.CurrentRole),
	}
	if pl, err := s.st.Q.GetPlayer(ctx, r.PlayerID); err == nil {
		rr.DisplayName = pl.DisplayName
	}
	return rr
}

func rolePtr(s *string) *api.RoleId {
	if s == nil {
		return nil
	}
	r := api.RoleId(*s)
	return &r
}
