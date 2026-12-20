package cli

import (
	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
)

// startDaemon makes sure the background daemon is running so goose-player and
// the /local API are available. restart replaces a running daemon so it
// resumes the newest session.
func startDaemon(cmd *cobra.Command, d *deps, restart bool) error {
	addr, err := daemonAddr(cmd)
	if err != nil {
		return err
	}
	if err := daemonCtl.ensure(cmd.Context(), d.dataDir, addr, restart); err != nil {
		return err
	}
	cliui.Success(cmd.OutOrStdout(), "goose-player: http://%s", addr)
	return nil
}
