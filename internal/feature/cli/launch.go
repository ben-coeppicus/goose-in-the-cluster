package cli

import (
	"io"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/tui"
)

// isInteractive reports whether both ends are terminals; the guided launcher
// only starts then, so pipes, CI and scripts keep today's behavior. Tests
// replace it.
var isInteractive = func(in io.Reader, out io.Writer) bool {
	fi, ok := in.(*os.File)
	if !ok {
		return false
	}
	fo, ok := out.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(fi.Fd())) && term.IsTerminal(int(fo.Fd()))
}

// launchTUI starts the guided launcher; tests replace it.
var launchTUI = func(cmd *cobra.Command) error {
	b := newTUIBackend(cmd)
	defer b.Close()
	return tui.Run(cmd.Context(), b, cmd.InOrStdin(), cmd.OutOrStdout())
}

// rootAction is the root command's action: help unless a terminal is attached and
// no arguments were given.
func rootAction(cmd *cobra.Command, args []string) error {
	if len(args) > 0 || !isInteractive(cmd.InOrStdin(), cmd.OutOrStdout()) {
		return cmd.Help()
	}
	return launchTUI(cmd)
}
