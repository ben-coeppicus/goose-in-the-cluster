package cli

import (
	"fmt"
	"runtime"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
)

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the goose version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			title := lipgloss.NewStyle().Bold(true).Render("goose")
			if _, err := fmt.Fprintf(out, "%s %s\n", title, buildinfo.Version); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(out, "commit: %s\nbuilt:  %s\ngo:     %s %s/%s\n",
				buildinfo.Commit, buildinfo.Date, runtime.Version(), runtime.GOOS, runtime.GOARCH); err != nil {
				return err
			}
			return nil
		},
	}
}
