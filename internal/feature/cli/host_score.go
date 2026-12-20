package cli

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newHostScoreCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "score", Short: "Show and adjudicate scores"}

	show := &cobra.Command{Use: "show", Short: "Show the run's scoreboard", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.GetScoreboardWithResponse(ctx, id)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() { printScoreboard(h.out, *r.JSON200) })
		})}

	adjust := &cobra.Command{Use: "adjust PLAYER_ID DIMENSION=DELTA...", Short: "Adjudicate a dispute: adjust a player's dimension scores (confirm)",
		Example: "  goose host score adjust 01J... teamwork=+2 speed=-1.5 --reason \"disputed outage assist\"",
		Args:    cobra.MinimumNArgs(2),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			if err := requireFlag(h.cmd, "reason"); err != nil {
				return err
			}
			reason, _ := h.cmd.Flags().GetString("reason")
			body := api.ScoreAdjustmentRequest{Reason: reason}
			for _, a := range args[1:] {
				dim, val, ok := strings.Cut(a, "=")
				d := api.ScoringDimension(dim)
				if !ok || !d.Valid() {
					return fmt.Errorf("bad adjustment %q: use DIMENSION=DELTA with dimension one of correctness, cost, learning, speed, style, teamwork", a)
				}
				delta, err := strconv.ParseFloat(val, 32)
				if err != nil {
					return fmt.Errorf("bad delta in %q: %w", a, err)
				}
				body.Adjustments = append(body.Adjustments, struct {
					Delta     float32              `json:"delta"`
					Dimension api.ScoringDimension `json:"dimension"`
				}{Delta: float32(delta), Dimension: d})
			}
			if ok, err := h.confirm(fmt.Sprintf("Adjust %s's scores (%s)? This is recorded in the debrief.", args[0], strings.Join(args[1:], " "))); err != nil || !ok {
				return err
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.AdjudicateScoreWithResponse(ctx, id, args[0], body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				cliui.Success(h.out, "Scores adjusted")
				if r.JSON200 != nil {
					printScoreboard(h.out, *r.JSON200)
				}
			})
		})}
	adjust.Flags().String("reason", "", "why the adjustment was made (required)")

	cmd.AddCommand(show, adjust)
	return cmd
}
