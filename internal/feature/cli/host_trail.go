package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newHostTrailCommand() *cobra.Command {
	c := &cobra.Command{Use: "trail", Short: "Show the cluster action trail (who did what; masked entries stay hidden)", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			p := &api.GetTrailParams{}
			if v, _ := h.cmd.Flags().GetInt("limit"); v > 0 {
				p.Limit = &v
			}
			if v, _ := h.cmd.Flags().GetString("cursor"); v != "" {
				p.Cursor = &v
			}
			r, err := h.api.GetTrailWithResponse(ctx, id, p)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				rows := [][]string{}
				for _, e := range r.JSON200.Items {
					who := orDash(short(deref(e.ActorPlayerId)))
					if e.Attribution == api.Hidden {
						who = "(masked)"
					}
					rows = append(rows, []string{fmt.Sprint(e.Seq), fmtTime(e.Time), e.Action, orDash(deref(e.ResourceRef)), who, string(e.Attribution)})
				}
				cliui.Table(h.out, []string{"SEQ", "TIME", "ACTION", "RESOURCE", "ACTOR", "ATTRIBUTION"}, rows)
				if n := r.JSON200.NextCursor; n != nil {
					cliui.Muted(h.out, "more: --cursor %s", *n)
				}
			})
		})}
	c.Flags().Int("limit", 0, "max entries")
	c.Flags().String("cursor", "", "continue from a previous page")
	return c
}

func newHostUnmaskCommand() *cobra.Command {
	c := &cobra.Command{Use: "unmask SEQ PLAYER_ID", Short: "Unmask a trail entry by naming the suspect (confirm)", Args: cobra.ExactArgs(2),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			var seq int
			if _, err := fmt.Sscanf(args[0], "%d", &seq); err != nil {
				return fmt.Errorf("SEQ must be a trail sequence number, got %q", args[0])
			}
			body := api.UnmaskRequest{SuspectPlayerId: args[1]}
			if ev, _ := h.cmd.Flags().GetStringSlice("evidence"); len(ev) > 0 {
				body.Evidence = &ev
			}
			if ok, err := h.confirm(fmt.Sprintf("Accuse %s of trail entry #%d?", args[1], seq)); err != nil || !ok {
				return err
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.UnmaskTrailEntryWithResponse(ctx, id, seq, &api.UnmaskTrailEntryParams{IdempotencyKey: idemKey()}, body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				if r.JSON200.Correct {
					cliui.Success(h.out, "Correct — entry #%d unmasked", seq)
				} else {
					cliui.Warn(h.out, "Wrong suspect for entry #%d", seq)
				}
			})
		})}
	c.Flags().StringSlice("evidence", nil, "supporting evidence (repeatable)")
	return c
}

func newHostRevealCommand() *cobra.Command {
	return &cobra.Command{Use: "reveal", Short: "Trigger the saboteur reveal now (confirm)", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			if ok, err := h.confirm("Reveal the saboteur to everyone now? The story shifts to its finale."); err != nil || !ok {
				return err
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.RevealSaboteurWithResponse(ctx, id)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				cliui.Success(h.out, "Saboteur revealed (%d/%d votes cast)", r.JSON200.VotesCast, r.JSON200.Eligible)
			})
		})}
}
