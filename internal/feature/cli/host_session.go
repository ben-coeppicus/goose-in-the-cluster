package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newHostTransferCommand() *cobra.Command {
	return &cobra.Command{Use: "transfer PLAYER_ID", Short: "Hand the host role to another player (confirm)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			if ok, err := h.confirm("Transfer the host role to " + args[0] + "? You lose host controls."); err != nil || !ok {
				return err
			}
			r, err := h.api.TransferHostWithResponse(ctx, api.HostTransferRequest{PlayerId: args[0]})
			if err := chk(r, err); err != nil {
				return err
			}
			cliui.Success(h.out, "Host role transferred to %s", args[0])
			return nil
		})}
}

func newHostRotateCodeCommand() *cobra.Command {
	return &cobra.Command{Use: "rotate-code", Short: "Rotate the join code (the old code stops working) (confirm)", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			if ok, err := h.confirm("Rotate the join code? Anyone holding the old code can no longer join."); err != nil || !ok {
				return err
			}
			r, err := h.api.RotateJoinCodeWithResponse(ctx)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				cliui.Success(h.out, "New join code: %s", r.JSON200.JoinCode)
				cliui.KV(h.out, "join link", r.JSON200.JoinLink)
			})
		})}
}

func newHostEndCommand() *cobra.Command {
	return &cobra.Command{Use: "end", Short: "End the session for everyone (confirm)", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			if ok, err := h.confirmTyped("Ending the session disconnects every player.", "end session"); err != nil || !ok {
				return err
			}
			r, err := h.api.EndSessionWithResponse(ctx)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON202, func() {
				cliui.Success(h.out, "Session %s", r.JSON202.State)
				if r.JSON202.DisposeCluster {
					cliui.Warn(h.out, "The provisioned cluster will be disposed of; run `goose session list` to follow it.")
				}
			})
		})}
}
