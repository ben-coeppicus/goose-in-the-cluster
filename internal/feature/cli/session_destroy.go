package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
)

func nowRFC() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func newSessionDestroyCommand() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "destroy JOB_ID",
		Short: "Dispose a provisioned cluster (FR-13)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return withDeps(cmd, func(d *deps) error {
				if !yes {
					ok, err := cliui.Confirm(stdin(cmd), cmd.OutOrStdout(),
						fmt.Sprintf("Destroy the cluster of job %s and everything running in it?", args[0]))
					if err != nil {
						return err
					}
					if !ok {
						cliui.Muted(cmd.OutOrStdout(), "Aborted; nothing was destroyed.")
						return nil
					}
				}
				return destroyJob(cmd, d, args[0])
			})
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}

// destroyJob destroys a provisioned cluster and waits for it to disappear.
func destroyJob(cmd *cobra.Command, d *deps, jobID string) error {
	out := cmd.OutOrStdout()
	if _, err := d.prov.Destroy(cmd.Context(), jobID); err != nil {
		return fmt.Errorf("destroy cluster: %w", err)
	}
	cliui.Muted(out, "Destroying cluster (job %s)...", jobID)
	final, err := waitForJob(cmd.Context(), d.prov, jobID, out)
	if err != nil {
		return err
	}
	if err := jobError("destroy", final); err != nil {
		return err
	}
	cliui.Success(out, "Cluster disposed.")
	return nil
}
