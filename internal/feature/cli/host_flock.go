package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newHostFlockCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "flock", Short: "Form and manage flocks (seats and roles)"}
	create := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a flock, optionally seating players and assigning namespaces",
		Args:  cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			players, _ := h.cmd.Flags().GetStringSlice("player")
			nss, _ := h.cmd.Flags().GetStringSlice("namespace")
			body := api.FlockCreateRequest{Name: args[0]}
			if len(players) > 0 {
				body.PlayerIds = &players
			}
			if len(nss) > 0 {
				body.HomeNamespaces = &nss
			}
			r, err := h.api.CreateFlockWithResponse(ctx, &api.CreateFlockParams{IdempotencyKey: idemKey()}, body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON201, func() {
				cliui.Success(h.out, "Flock %q created (%s)", r.JSON201.Name, r.JSON201.Id)
			})
		}),
	}
	create.Flags().StringSlice("player", nil, "player id to seat (repeatable)")
	create.Flags().StringSlice("namespace", nil, "home namespace (repeatable)")

	list := &cobra.Command{Use: "list", Short: "List flocks", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			r, err := h.api.ListFlocksWithResponse(ctx)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() { printFlocks(h, r.JSON200.Items) })
		})}

	show := &cobra.Command{Use: "show FLOCK_ID", Short: "Show a flock", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			r, err := h.api.GetFlockWithResponse(ctx, args[0])
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				f := r.JSON200
				cliui.Title(h.out, "Flock "+f.Name)
				cliui.KV(h.out, "id", f.Id)
				cliui.KV(h.out, "players", fmt.Sprint(len(f.PlayerIds)))
				cliui.KV(h.out, "namespaces", orDash(strings.Join(f.HomeNamespaces, ", ")))
				cliui.KV(h.out, "active run", orDash(deref(f.ActiveRunId)))
			})
		})}

	add := &cobra.Command{Use: "add FLOCK_ID PLAYER_ID", Short: "Seat a player in a flock", Args: cobra.ExactArgs(2),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			r, err := h.api.AddFlockMemberWithResponse(ctx, args[0], api.FlockMemberRequest{PlayerId: args[1]})
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				cliui.Success(h.out, "Seated %s in %s (%d players)", short(args[1]), r.JSON200.Name, len(r.JSON200.PlayerIds))
			})
		})}

	remove := &cobra.Command{Use: "remove FLOCK_ID PLAYER_ID", Short: "Remove a player from a flock", Args: cobra.ExactArgs(2),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			if ok, err := h.confirm(fmt.Sprintf("Remove player %s from flock %s?", args[1], args[0])); err != nil || !ok {
				return err
			}
			r, err := h.api.RemoveFlockMemberWithResponse(ctx, args[0], args[1])
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() { cliui.Success(h.out, "Removed %s from %s", short(args[1]), r.JSON200.Name) })
		})}

	setRole := &cobra.Command{Use: "set-role PLAYER_ID ROLE", Short: "Assign a player's role (developer, sre, security, network, observability, release, lead, intern)",
		Args: cobra.ExactArgs(2),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			role := api.RoleId(strings.ToLower(args[1]))
			if !role.Valid() {
				return fmt.Errorf("unknown role %q", args[1])
			}
			r, err := h.api.SetPlayerRoleWithResponse(ctx, args[0], api.RoleAssignRequest{Role: role})
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				cliui.Success(h.out, "%s is now %s", r.JSON200.DisplayName, role)
			})
		})}

	seat := &cobra.Command{Use: "seat FLOCK_ID", Short: "Show a flock's seats: players, roles and connection state", Args: cobra.ExactArgs(1),
		RunE: hostRun(runFlockSeats)}

	release := &cobra.Command{Use: "release PLAYER_ID", Short: "Release a player's seat: kicks the player and frees the seat (confirm)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			if ok, err := h.confirm("Release player " + args[0] + "'s seat? They are removed from the session."); err != nil || !ok {
				return err
			}
			r, err := h.api.KickPlayerWithResponse(ctx, args[0])
			if err := chk(r, err); err != nil {
				return err
			}
			cliui.Success(h.out, "Seat of %s released", short(args[0]))
			return nil
		})}

	dissolve := &cobra.Command{Use: "dissolve FLOCK_ID", Short: "Dissolve a flock (confirm)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			if ok, err := h.confirm("Dissolve flock " + args[0] + "? Its seats are released."); err != nil || !ok {
				return err
			}
			r, err := h.api.DissolveFlockWithResponse(ctx, args[0])
			if err := chk(r, err); err != nil {
				return err
			}
			cliui.Success(h.out, "Flock %s dissolved", args[0])
			return nil
		})}

	cmd.AddCommand(create, list, show, add, remove, setRole, seat, release, dissolve)
	return cmd
}

func printFlocks(h *hostEnv, flocks []api.Flock) {
	rows := make([][]string, 0, len(flocks))
	for _, f := range flocks {
		rows = append(rows, []string{f.Id, f.Name, fmt.Sprint(len(f.PlayerIds)), orDash(strings.Join(f.HomeNamespaces, ",")), orDash(short(deref(f.ActiveRunId)))})
	}
	cliui.Table(h.out, []string{"ID", "NAME", "PLAYERS", "NAMESPACES", "RUN"}, rows)
}

// runFlockSeats joins a flock with the player list to show seats and roles.
func runFlockSeats(ctx context.Context, h *hostEnv, args []string) error {
	fr, err := h.api.GetFlockWithResponse(ctx, args[0])
	if err := chk(fr, err); err != nil {
		return err
	}
	pr, err := h.api.ListPlayersWithResponse(ctx)
	if err := chk(pr, err); err != nil {
		return err
	}
	in := map[string]bool{}
	for _, id := range fr.JSON200.PlayerIds {
		in[id] = true
	}
	var seats []api.Player
	for _, p := range pr.JSON200.Items {
		if in[p.Id] {
			seats = append(seats, p)
		}
	}
	return h.emit(seats, func() {
		cliui.Title(h.out, "Seats — "+fr.JSON200.Name)
		rows := make([][]string, 0, len(seats))
		for _, p := range seats {
			rows = append(rows, []string{p.Id, p.DisplayName, fmtRole(p.Role), string(p.Connection), fmtBool(p.SeatHeld), fmtBool(p.IsHost)})
		}
		cliui.Table(h.out, []string{"ID", "PLAYER", "ROLE", "CONNECTION", "SEAT HELD", "HOST"}, rows)
	})
}
