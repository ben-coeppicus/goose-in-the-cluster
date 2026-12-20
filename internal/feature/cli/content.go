package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

func newContentCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "content",
		Short: "List modules, validate content and manage content sources",
	}
	cmd.AddCommand(newContentListCommand(), newContentValidateCommand(), newContentSourcesCommand())
	return cmd
}

func newContentListCommand() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List modules from the operator, or from a local content directory with --path",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if path != "" {
				return listLocalModules(cmd, path)
			}
			c, done, err := clientFor(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.API().ListModulesWithResponse(cmd.Context(), &api.ListModulesParams{})
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			rows := [][]string{}
			if r.JSON200 != nil {
				for _, m := range r.JSON200.Items {
					lock := ""
					if !m.Unlocked {
						lock = "locked"
					}
					rows = append(rows, []string{string(m.Slug), m.Title, string(m.CompanySlug), string(m.LengthBand), string(m.Difficulty), lock})
				}
			}
			if len(rows) == 0 {
				cliui.Muted(out, "No modules. Add a content source: goose content sources add REPO_URL")
				return nil
			}
			cliui.Table(out, []string{"MODULE", "TITLE", "COMPANY", "LENGTH", "DIFFICULTY", ""}, rows)
			return nil
		},
	}
	cmd.Flags().StringVar(&path, "path", "", "list modules in a local content directory instead of asking the operator")
	return cmd
}

// listLocalModules loads a content directory with the same loader the
// operator uses and lists its modules.
func listLocalModules(cmd *cobra.Command, path string) error {
	b, err := pkgcontent.LoadFS(os.DirFS(path), ".")
	if err != nil {
		return fmt.Errorf("load content from %s: %w", path, err)
	}
	rows := make([][]string, 0, len(b.Modules))
	for _, m := range b.Modules {
		rows = append(rows, []string{m.Slug, m.Title, m.CompanySlug, m.LengthBand, m.Difficulty})
	}
	if len(rows) == 0 {
		cliui.Warn(cmd.OutOrStdout(), "No modules found in %s.", path)
		return nil
	}
	cliui.Table(cmd.OutOrStdout(), []string{"MODULE", "TITLE", "COMPANY", "LENGTH", "DIFFICULTY"}, rows)
	return nil
}

func newContentValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate PATH",
		Short: "Validate a local content directory (same rules the operator applies)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rep, err := daemon.ValidateLocalContent(args[0])
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for _, i := range rep.Warnings {
				cliui.Warn(out, "%s: %s", i.Path, i.Message)
			}
			for _, i := range rep.Errors {
				cliui.Error(out, "%s: %s", i.Path, i.Message)
			}
			cliui.KV(out, "Modules", fmt.Sprint(ptr.Deref(rep.Found.Modules)))
			cliui.KV(out, "Roles", fmt.Sprint(ptr.Deref(rep.Found.Roles)))
			cliui.KV(out, "Chaos packs", fmt.Sprint(ptr.Deref(rep.Found.ChaosPacks)))
			cliui.KV(out, "Skins", fmt.Sprint(ptr.Deref(rep.Found.Skins)))
			if !rep.Valid {
				return fmt.Errorf("content is invalid: %d error(s)", len(rep.Errors))
			}
			cliui.Success(out, "Content is valid.")
			return nil
		},
	}
}
