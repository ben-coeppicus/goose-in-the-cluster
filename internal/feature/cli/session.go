package cli

import "github.com/spf13/cobra"

func newSessionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "session",
		Short: "Create, join, end and inspect game sessions",
	}
	cmd.AddCommand(
		newSessionCreateCommand(),
		newSessionJoinCommand(),
		newSessionLoginCommand(),
		newSessionEndCommand(),
		newSessionListCommand(),
		newSessionStatusCommand(),
		newSessionDestroyCommand(),
	)
	return cmd
}
