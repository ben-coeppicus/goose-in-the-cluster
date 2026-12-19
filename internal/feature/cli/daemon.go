package cli

import (
	"errors"

	"github.com/spf13/cobra"
)

// newDaemonCommand is the hidden entry point for the player-side background
// process (FR-5): joining a session re-execs goose as this daemon, which
// keeps the player live with the game and serves goose-player on localhost.
// Scaffold stub only — the session join flow implements it.
func newDaemonCommand() *cobra.Command {
	return &cobra.Command{
		Use:    "daemon",
		Short:  "Run the goose background process (serves goose-player on localhost)",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return errors.New("goose daemon is not implemented yet (FR-5)")
		},
	}
}
