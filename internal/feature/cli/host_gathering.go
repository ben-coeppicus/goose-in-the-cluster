package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// newHostGatheringCommand covers many-flock gatherings: the operator models a
// gathering as several flocks sharing the cluster, so these commands compose
// the flocks, honks (cross-flock help requests) and penalty endpoints.
func newHostGatheringCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "gathering", Short: "Many-flock gatherings: flocks, honks and penalties"}

	create := &cobra.Command{
		Use:   "create --flock NAME[=PLAYER,PLAYER...] ...",
		Short: "Create several flocks at once (repeat --flock)",
		Args:  cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			specs, _ := h.cmd.Flags().GetStringArray("flock")
			if len(specs) < 2 {
				return fmt.Errorf("a gathering needs at least two --flock values (use `host flock create` for one)")
			}
			var made []api.Flock
			for _, spec := range specs {
				name, members, _ := strings.Cut(spec, "=")
				body := api.FlockCreateRequest{Name: name}
				if members != "" {
					ps := strings.Split(members, ",")
					body.PlayerIds = &ps
				}
				r, err := h.api.CreateFlockWithResponse(ctx, &api.CreateFlockParams{IdempotencyKey: idemKey()}, body)
				if err := chk(r, err); err != nil {
					return fmt.Errorf("creating flock %q (created %d before failing): %w", name, len(made), err)
				}
				made = append(made, *r.JSON201)
			}
			return h.emit(made, func() {
				cliui.Success(h.out, "Gathering of %d flocks formed", len(made))
				printFlocks(h, made)
			})
		}),
	}
	create.Flags().StringArray("flock", nil, "flock spec NAME or NAME=playerId,playerId (repeatable)")

	list := &cobra.Command{Use: "list", Short: "List the gathering's flocks", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			r, err := h.api.ListFlocksWithResponse(ctx)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() { printFlocks(h, r.JSON200.Items) })
		})}

	show := &cobra.Command{Use: "show", Short: "Flocks, open honks and flags across the gathering", Args: cobra.NoArgs,
		RunE: hostRun(runGatheringShow)}
	show.Flags().String("honk-status", "open", "honk status filter: open, answered or expired")

	flock := &cobra.Command{Use: "flock FLOCK_ID", Short: "Show a flock's geese (moods, roles)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			r, err := h.api.GetFlockGeeseWithResponse(ctx, args[0])
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				rows := [][]string{}
				for _, g := range r.JSON200.Items {
					rows = append(rows, []string{g.PlayerId, g.DisplayName, fmtRole(g.Role), string(g.Mood)})
				}
				cliui.Table(h.out, []string{"PLAYER", "NAME", "ROLE", "MOOD"}, rows)
			})
		})}

	honk := &cobra.Command{Use: "honk FLOCK_ID", Short: "Call a honk (ask the gathering for cross-flock help) for a flock", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			msg, _ := h.cmd.Flags().GetString("message")
			obj, _ := h.cmd.Flags().GetString("objective")
			body := api.HonkRequest{}
			if msg != "" {
				body.Message = &msg
			}
			if obj != "" {
				body.ObjectiveId = &obj
			}
			r, err := h.api.CallHonkWithResponse(ctx, args[0], &api.CallHonkParams{IdempotencyKey: idemKey()}, body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON201, func() { cliui.Success(h.out, "Honk %s called for flock %s", r.JSON201.Id, args[0]) })
		})}
	honk.Flags().String("message", "", "what the flock needs help with")
	honk.Flags().String("objective", "", "objective id the honk is about")

	penalize := &cobra.Command{Use: "penalize FLOCK_ID", Short: "Penalize a flock for rule-breaking (confirm)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			if err := requireFlag(h.cmd, "points", "reason"); err != nil {
				return err
			}
			pts, _ := h.cmd.Flags().GetFloat32("points")
			reason, _ := h.cmd.Flags().GetString("reason")
			pl, _ := h.cmd.Flags().GetString("player")
			if ok, err := h.confirm(fmt.Sprintf("Deduct %.1f points from flock %s (%s)?", pts, args[0], reason)); err != nil || !ok {
				return err
			}
			body := api.PenaltyRequest{Points: pts, Reason: reason}
			if pl != "" {
				body.PlayerId = &pl
			}
			r, err := h.api.PenalizeFlockWithResponse(ctx, args[0], body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON201, func() { cliui.Success(h.out, "Penalty %s applied (-%.1f)", r.JSON201.Id, pts) })
		})}
	penalize.Flags().Float32("points", 0, "points to deduct")
	penalize.Flags().String("reason", "", "why (shown in the debrief)")
	penalize.Flags().String("player", "", "attribute to one player (optional)")

	cmd.AddCommand(create, list, show, flock, honk, penalize)
	return cmd
}

func runGatheringShow(ctx context.Context, h *hostEnv, _ []string) error {
	fr, err := h.api.ListFlocksWithResponse(ctx)
	if err := chk(fr, err); err != nil {
		return err
	}
	st, _ := h.cmd.Flags().GetString("honk-status")
	hs := api.HonkStatus(st)
	hr, err := h.api.ListHonksWithResponse(ctx, &api.ListHonksParams{Status: &hs})
	if err := chk(hr, err); err != nil {
		return err
	}
	lr, err := h.api.ListFlagsWithResponse(ctx)
	if err := chk(lr, err); err != nil {
		return err
	}
	view := map[string]any{"flocks": fr.JSON200.Items, "honks": hr.JSON200.Items, "flags": lr.JSON200.Items}
	return h.emit(view, func() {
		cliui.Title(h.out, "Gathering")
		printFlocks(h, fr.JSON200.Items)
		cliui.Title(h.out, fmt.Sprintf("Honks (%s)", st))
		rows := [][]string{}
		for _, k := range hr.JSON200.Items {
			rows = append(rows, []string{k.Id, short(k.FlockId), string(k.Status), orDash(deref(k.Message)), fmtTime(k.At)})
		}
		cliui.Table(h.out, []string{"ID", "FLOCK", "STATUS", "MESSAGE", "AT"}, rows)
		cliui.KV(h.out, "flags pending", fmt.Sprint(len(lr.JSON200.Items)))
	})
}
