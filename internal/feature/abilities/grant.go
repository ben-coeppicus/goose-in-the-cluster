package abilities

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

// GrantForRole gives a player exactly their role's abilities, with fresh uses:
// abilities of the role they held before are withdrawn (role rotation and
// swaps must not leave a seat with two roles' powers), and a re-grant at a new
// run restores per-run uses. An ability with no uses limit is unlimited.
func GrantForRole(ctx context.Context, st *store.Store, c *content.Service, playerID, roleID string) error {
	role, err := c.InternalRole(ctx, roleID)
	if err != nil {
		return err
	}
	if err := st.Q.RevokeAbilityGrants(ctx, playerID); err != nil {
		return apperr.Wrap(err)
	}
	for _, a := range role.Abilities {
		var uses *int64
		if a.Uses > 0 {
			u := int64(a.Uses)
			uses = &u
		}
		if err := st.Q.GrantAbility(ctx, storegen.GrantAbilityParams{
			PlayerID: playerID, AbilityID: a.ID, Kind: a.Kind, Name: a.Name,
			Description: a.Description, UsesLeft: uses,
		}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}
