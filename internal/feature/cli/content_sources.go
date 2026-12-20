package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newContentSourcesCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sources",
		Short: "Manage the operator's content sources (git repositories of modules)",
	}
	cmd.AddCommand(newSourcesListCommand(), newSourcesAddCommand(), newSourcesRemoveCommand(), newSourcesSyncCommand())
	return cmd
}

func printSources(cmd *cobra.Command, items []api.ContentSource) {
	rows := make([][]string, 0, len(items))
	for _, s := range items {
		rows = append(rows, []string{s.Id, string(s.Kind), s.RepoUrl, ptr.Deref(s.Ref), string(s.State), fmt.Sprint(s.ModuleCount), ptr.Deref(s.Error)})
	}
	cliui.Table(cmd.OutOrStdout(), []string{"ID", "KIND", "REPO", "REF", "STATE", "MODULES", "ERROR"}, rows)
}

func newSourcesListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List content sources",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, done, err := clientFor(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.API().ListContentSourcesWithResponse(cmd.Context(), &api.ListContentSourcesParams{})
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			if r.JSON200 == nil || len(r.JSON200.Items) == 0 {
				cliui.Muted(cmd.OutOrStdout(), "No content sources. Add one: goose content sources add REPO_URL")
				return nil
			}
			printSources(cmd, r.JSON200.Items)
			return nil
		},
	}
}

func newSourcesAddCommand() *cobra.Command {
	var ref string
	cmd := &cobra.Command{
		Use:   "add REPO_URL",
		Short: "Point the operator at a content repository (host only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, done, err := clientFor(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.API().AddContentSourceWithResponse(cmd.Context(), api.ContentSourceRequest{RepoUrl: args[0], Ref: ptr.OrNil(ref)})
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			if r.JSON201 != nil {
				cliui.Success(cmd.OutOrStdout(), "Added source %s (%s). Sync it with `goose content sources sync %s`.", r.JSON201.Id, r.JSON201.RepoUrl, r.JSON201.Id)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&ref, "ref", "", "branch, tag or commit (default: the repository's default branch)")
	return cmd
}

func newSourcesRemoveCommand() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "remove SOURCE_ID",
		Short: "Remove a content source (host only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if !yes {
				ok, err := cliui.Confirm(stdin(cmd), out, fmt.Sprintf("Remove content source %s and its modules?", args[0]))
				if err != nil {
					return err
				}
				if !ok {
					cliui.Muted(out, "Aborted; the source was kept.")
					return nil
				}
			}
			c, done, err := clientFor(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.API().RemoveContentSourceWithResponse(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			cliui.Success(out, "Removed source %s.", args[0])
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}

func newSourcesSyncCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "sync SOURCE_ID",
		Short: "Re-fetch a content source now (host only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, done, err := clientFor(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.API().SyncContentSourceWithResponse(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			cliui.Success(cmd.OutOrStdout(), "Sync of %s started.", args[0])
			return nil
		},
	}
}
