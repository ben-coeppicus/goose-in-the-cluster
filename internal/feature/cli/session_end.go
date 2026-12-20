package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
)

func newSessionEndCommand() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "end",
		Short: "End the session (host only); provisioned clusters are then disposed after confirmation",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return withDeps(cmd, func(d *deps) error { return endSession(cmd, d, yes) })
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip confirmation prompts (also disposes a provisioned cluster)")
	return cmd
}

func endSession(cmd *cobra.Command, d *deps, yes bool) error {
	ctx, out := cmd.Context(), cmd.OutOrStdout()
	row, err := currentSession(cmd, d.local)
	if err != nil {
		return err
	}
	if row.IsHost == 0 {
		return errors.New("only the host can end the session; leave it with `goose daemon stop` instead")
	}
	if !yes {
		ok, err := cliui.Confirm(stdin(cmd), out, fmt.Sprintf("End session %s for everyone? This cannot be undone.", row.SessionID))
		if err != nil {
			return err
		}
		if !ok {
			cliui.Muted(out, "Aborted; the session is still running.")
			return nil
		}
	}
	client, err := clientForSession(d.local, row)
	if err != nil {
		return err
	}
	res, err := client.EndSession(ctx)
	if err != nil {
		if opclient.IsUnauthorized(err) {
			return fmt.Errorf("end session: your host token was rejected (%w); rejoin with `goose session join --host-key KEY --operator-url URL`", err)
		}
		return fmt.Errorf("end session: %w", err)
	}
	if err := d.st.Q.EndLocalSession(ctx, localgen.EndLocalSessionParams{LastSeenAt: nowRFC(), SessionID: row.SessionID}); err != nil {
		return err
	}
	cliui.Success(out, "Session %s ended.", row.SessionID)
	if stopped, err := daemonCtl.stop(ctx, d.dataDir); err != nil {
		cliui.Warn(out, "could not stop the daemon: %v", err)
	} else if stopped {
		cliui.Muted(out, "daemon stopped")
	}
	if !res.DisposeCluster || row.ProvisionJobID == "" {
		cliui.Muted(out, "Your cluster was left running. Remove the operator with `goose operator undeploy` when you are done.")
		return nil
	}
	return disposeProvisioned(cmd, d, row.ProvisionJobID, yes)
}

// disposeProvisioned destroys the goose-provisioned cluster after confirming.
func disposeProvisioned(cmd *cobra.Command, d *deps, jobID string, yes bool) error {
	out := cmd.OutOrStdout()
	if !yes {
		ok, err := cliui.Confirm(stdin(cmd), out, fmt.Sprintf("Destroy the provisioned cluster (job %s) now? Billing stops once it is gone.", jobID))
		if err != nil {
			return err
		}
		if !ok {
			cliui.Warn(out, "Cluster kept and still billing. Destroy it later: goose session destroy %s", jobID)
			return nil
		}
	}
	return destroyJob(cmd, d, jobID)
}
