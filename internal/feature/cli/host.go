package cli

import "github.com/spf13/cobra"

// newHostCommand is the `goose host` group: the host's run-time controls
// (FR-95). Subcommands live in host_*.go; shared plumbing in host_support.go.
func newHostCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "host",
		Short: "Host controls: flocks, runs, chaos, scoring and story",
		Long: "Host controls for the current session (FR-95). All commands need the host " +
			"role; the run defaults to the session's active run (override with --run).",
	}
	pf := cmd.PersistentFlags()
	pf.String("session", "", "local session id (default: newest active session)")
	pf.String("run", "", "run id (default: the session's active run)")
	pf.StringP("output", "o", "table", "output format for read commands: table or json")
	pf.BoolP("yes", "y", false, "skip confirmation prompts for destructive actions")
	cmd.AddCommand(
		newHostFlockCommand(),
		newHostGatheringCommand(),
		newHostRunCommand(),
		newHostClusterResetCommand(),
		newHostChaosCommand(),
		newHostAssistCommand(),
		newHostBeatCommand(),
		newHostCliffhangerCommand(),
		newHostSnapshotCommand(),
		newHostMuteCommand(),
		newHostUnmuteCommand(),
		newHostMessageCommand(),
		newHostScoreCommand(),
		newHostRevealCommand(),
		newHostTrailCommand(),
		newHostUnmaskCommand(),
		newHostTransferCommand(),
		newHostRotateCodeCommand(),
		newHostEndCommand(),
		newHostDashboardCommand(),
	)
	return cmd
}
