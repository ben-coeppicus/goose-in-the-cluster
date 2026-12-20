package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
)

func newOperatorCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "operator",
		Short: "Deploy, inspect and remove the goose-operator in a cluster",
	}
	cmd.AddCommand(newOperatorDeployCommand(), newOperatorInspectCommand(), newOperatorUndeployCommand())
	return cmd
}

func newOperatorDeployCommand() *cobra.Command {
	var df deployFlags
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy the operator (FR-8/81); brought clusters get a preview and a disposable acknowledgement",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			t, err := targetFrom(cmd)
			if err != nil {
				return err
			}
			opts, err := df.options(cmd, buildinfo.Version)
			if err != nil {
				return err
			}
			return withDeps(cmd, func(d *deps) error {
				res, err := deployOperator(cmd, d, t, opts, df.acknowledgeDisposable)
				if err != nil {
					return err
				}
				out := cmd.OutOrStdout()
				cliui.Success(out, "goose-operator is running (%s, %d/%d ready).", res.Status.Version, res.Status.ReadyReplicas, res.Status.Replicas)
				if res.HostKey != "" {
					printHostKey(cmd, res.HostKey)
				}
				cliui.Muted(out, "Next: goose session join JOIN_CODE --operator-url URL  (or use `goose session create` to do it all)")
				return nil
			})
		},
	}
	addTargetFlags(cmd)
	df.bind(cmd)
	return cmd
}

func newOperatorInspectCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "inspect",
		Short: "Show the deployed operator's status",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			t, err := targetFrom(cmd)
			if err != nil {
				return err
			}
			return withDeps(cmd, func(d *deps) error {
				st, err := d.op.Inspect(cmd.Context(), t)
				if err != nil {
					return fmt.Errorf("inspect operator: %w", err)
				}
				printStatus(cmd, st)
				return nil
			})
		},
	}
	addTargetFlags(cmd)
	return cmd
}

func printStatus(cmd *cobra.Command, st deploy.Status) {
	out := cmd.OutOrStdout()
	if !st.Deployed {
		cliui.Warn(out, "goose-operator is not deployed. Run `goose operator deploy`.")
		return
	}
	health := "unhealthy"
	if st.Healthy {
		health = "healthy"
	}
	cliui.Title(out, "goose-operator")
	cliui.KV(out, "Status", health)
	cliui.KV(out, "Version", st.Version)
	cliui.KV(out, "Image", st.Image)
	cliui.KV(out, "Replicas", fmt.Sprintf("%d/%d ready", st.ReadyReplicas, st.Replicas))
	cliui.KV(out, "In-cluster URL", st.URL)
}

func newOperatorUndeployCommand() *cobra.Command {
	var removePlayArea, yes bool
	cmd := &cobra.Command{
		Use:   "undeploy",
		Short: "Remove the operator; --remove-play-area also deletes play-area namespaces",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			t, err := targetFrom(cmd)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			question := "Remove goose-operator from this cluster?"
			if removePlayArea {
				question = "Remove goose-operator AND every play-area namespace (all game workloads)?"
			}
			if !yes {
				ok, err := cliui.Confirm(stdin(cmd), out, question)
				if err != nil {
					return err
				}
				if !ok {
					cliui.Muted(out, "Aborted; nothing was removed.")
					return nil
				}
			}
			return withDeps(cmd, func(d *deps) error {
				removed, err := d.op.Undeploy(cmd.Context(), t, deploy.UndeployOptions{RemovePlayArea: removePlayArea})
				if err != nil {
					return fmt.Errorf("undeploy operator: %w", err)
				}
				cliui.Success(out, "Removed %d object(s).", len(removed))
				return nil
			})
		},
	}
	addTargetFlags(cmd)
	cmd.Flags().BoolVar(&removePlayArea, "remove-play-area", false, "also delete play-area namespaces (destructive)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}
