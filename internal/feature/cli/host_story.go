package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newHostAssistCommand() *cobra.Command {
	c := &cobra.Command{Use: "assist", Short: "Assist a struggling flock or player with a nudge", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			f := h.cmd.Flags()
			body := api.AssistRequest{}
			if v, _ := f.GetString("note"); v != "" {
				body.Note = &v
			}
			if v, _ := f.GetString("objective"); v != "" {
				body.ObjectiveId = &v
			}
			if v, _ := f.GetString("player"); v != "" {
				body.PlayerId = &v
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.AssistFlockWithResponse(ctx, id, body)
			if err := chk(r, err); err != nil {
				return err
			}
			cliui.Success(h.out, "Assist sent")
			return nil
		})}
	c.Flags().String("note", "", "hint text shown to the flock")
	c.Flags().String("objective", "", "objective the flock is stuck on")
	c.Flags().String("player", "", "assist one player only")
	return c
}

func newHostBeatCommand() *cobra.Command {
	c := &cobra.Command{Use: "beat", Short: "Inject a story beat into the run", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			if err := requireFlag(h.cmd, "title", "body"); err != nil {
				return err
			}
			f := h.cmd.Flags()
			title, _ := f.GetString("title")
			text, _ := f.GetString("body")
			body := api.ManualBeatRequest{Title: title, Body: text}
			if v, _ := f.GetString("speaker"); v != "" {
				sp := api.ManualBeatRequestSpeaker(v)
				if !sp.Valid() {
					return fmt.Errorf("--speaker must be honkbert, chaos-goose or character")
				}
				body.Speaker = &sp
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.InjectBeatWithResponse(ctx, id, &api.InjectBeatParams{}, body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON201, func() { cliui.Success(h.out, "Beat %q injected (%s)", r.JSON201.Title, r.JSON201.Id) })
		})}
	c.Flags().String("title", "", "beat title (required)")
	c.Flags().String("body", "", "beat text, markdown (required)")
	c.Flags().String("speaker", "", "honkbert, chaos-goose or character")
	return c
}

func newHostCliffhangerCommand() *cobra.Command {
	c := &cobra.Command{Use: "cliffhanger TEXT", Short: "Save a cliffhanger for the next session (capstone)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.SaveCliffhangerWithResponse(ctx, id, api.CliffhangerRequest{Text: args[0]})
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() { cliui.Success(h.out, "Cliffhanger saved; the campaign resumes from it") })
		})}
	return c
}

func newHostSnapshotCommand() *cobra.Command {
	c := &cobra.Command{Use: "snapshot", Short: "Export a run snapshot (resume later or on another cluster)", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.SnapshotRunWithResponse(ctx, id)
			if err := chk(r, err); err != nil {
				return err
			}
			if path, _ := h.cmd.Flags().GetString("file"); path != "" {
				raw, _ := json.MarshalIndent(r.JSON200, "", "  ")
				if err := os.WriteFile(path, raw, 0o600); err != nil {
					return err
				}
				cliui.Success(h.out, "Snapshot of run %s written to %s", short(id), path)
				return nil
			}
			return h.emit(r.JSON200, func() {
				cliui.Success(h.out, "Snapshot taken at %s", fmtTime(r.JSON200.ExportedAt))
				cliui.Muted(h.out, "Use --file PATH or -o json to keep it.")
			})
		})}
	c.Flags().String("file", "", "write the snapshot JSON to this file")
	return c
}

func newHostMuteCommand() *cobra.Command {
	c := &cobra.Command{Use: "mute PLAYER_ID", Short: "Mute a player in table talk (votes and accusations unaffected)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			body := api.MuteRequest{PlayerId: args[0]}
			if h.cmd.Flags().Changed("minutes") {
				m, _ := h.cmd.Flags().GetInt("minutes")
				if m < 1 {
					return fmt.Errorf("--minutes must be at least 1")
				}
				body.DurationMinutes = &m
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.MutePlayerWithResponse(ctx, id, body)
			if err := chk(r, err); err != nil {
				return err
			}
			// The operator answers 204 although the spec documents 200 + Player;
			// accept both so the CLI works against either.
			name := body.PlayerId
			if r.JSON200 != nil {
				name = r.JSON200.DisplayName
			}
			return h.emit(r.JSON200, func() { cliui.Success(h.out, "%s muted", name) })
		})}
	c.Flags().Int("minutes", 0, "mute duration in minutes (default: rest of the run)")
	return c
}

func newHostUnmuteCommand() *cobra.Command {
	return &cobra.Command{Use: "unmute PLAYER_ID", Short: "Lift a player's mute in table talk", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.UnmutePlayerWithResponse(ctx, id, args[0])
			if err := chk(r, err); err != nil {
				return err
			}
			cliui.Success(h.out, "%s unmuted", args[0])
			return nil
		})}
}

func newHostMessageCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "message", Short: "Moderate table-talk messages"}
	del := &cobra.Command{Use: "delete MESSAGE_ID", Short: "Delete a message (it is tombstoned in replays) (confirm)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			if ok, err := h.confirm("Delete message " + args[0] + "?"); err != nil || !ok {
				return err
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.DeleteMessageWithResponse(ctx, id, args[0])
			if err := chk(r, err); err != nil {
				return err
			}
			cliui.Success(h.out, "Message %s deleted", short(args[0]))
			return nil
		})}
	cmd.AddCommand(del)
	return cmd
}
