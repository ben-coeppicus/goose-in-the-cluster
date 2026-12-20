package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newConfigProfileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Show, export or delete your local profile and data (FR-89/90)",
		Long: "Your local-bound profile (career, badges, personal bests, session history)\n" +
			"lives on this machine only. These commands use the running daemon when it\n" +
			"is up, otherwise the local store directly. Keychain tokens are never exported.",
	}
	cmd.AddCommand(newProfileShowCommand(), newProfileExportCommand(), newProfileDeleteCommand())
	return cmd
}

func newProfileShowCommand() *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show the local profile",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, done, _, err := profileAPI(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.GetLocalProfileWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			p := r.JSON200
			if p == nil {
				return fmt.Errorf("empty profile response")
			}
			out := cmd.OutOrStdout()
			if output == "json" || output == "yaml" {
				return encodeView(out, output, p)
			}
			cliui.Title(out, "Local profile")
			cliui.KV(out, "Name", derefOrDash(p.DisplayName))
			cliui.KV(out, "Language", derefOrDash(p.Language))
			cliui.KV(out, "Rank", string(p.Career.Rank))
			cliui.KV(out, "Badges", fmt.Sprint(len(p.Badges)))
			cliui.KV(out, "Personal bests", fmt.Sprint(len(p.PersonalBests)))
			return nil
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "table", "output format: table, json or yaml")
	return cmd
}

func newProfileExportCommand() *cobra.Command {
	var file string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export all local data as JSON (to stdout, or --file)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, done, _, err := profileAPI(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.ExportLocalProfileWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			var pretty bytes.Buffer
			if err := json.Indent(&pretty, r.Body, "", "  "); err != nil {
				return fmt.Errorf("format export: %w", err)
			}
			pretty.WriteByte('\n')
			if file == "" {
				_, err = cmd.OutOrStdout().Write(pretty.Bytes())
				return err
			}
			if err := os.WriteFile(file, pretty.Bytes(), 0o600); err != nil {
				return fmt.Errorf("write export %s: %w", file, err)
			}
			cliui.Success(cmd.OutOrStdout(), "Exported local data to %s (no keychain tokens included).", file)
			return nil
		},
	}
	cmd.Flags().StringVar(&file, "file", "", "write the export to this file (0600) instead of stdout")
	return cmd
}

func newProfileDeleteCommand() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Erase all local data: profile, session history and session tokens",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			if !yes {
				ok, err := cliui.Confirm(cmd.InOrStdin(), out,
					"Permanently delete your local profile, session history and session tokens?")
				if err != nil {
					return err
				}
				if !ok {
					cliui.Muted(out, "Aborted; nothing deleted.")
					return nil
				}
			}
			c, done, _, err := profileAPI(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.DeleteLocalProfileWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			cliui.Success(out, "Local data deleted. Provider tokens stay in the keychain (see `goose config tokens`).")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask for confirmation")
	return cmd
}

func newConfigLanguageCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "language CODE",
		Short:             "Set the language stored in your local profile (e.g. en, de)",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: cobra.FixedCompletions([]string{"en", "de"}, cobra.ShellCompDirectiveNoFileComp),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.ValidateValue(config.KeySessionLanguage, args[0]); err != nil {
				return err
			}
			c, done, _, err := profileAPI(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.UpdateLocalProfileWithResponse(cmd.Context(), api.LocalProfilePatch{Language: &args[0]})
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			cliui.Success(cmd.OutOrStdout(), "Profile language set to %s.", args[0])
			return nil
		},
	}
}

func newConfigMetricsCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "metrics yes|no",
		Short:             "Answer the anonymous-metrics consent (same as `goose metrics consent`)",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: cobra.FixedCompletions([]string{"yes", "no"}, cobra.ShellCompDirectiveNoFileComp),
		RunE: func(cmd *cobra.Command, args []string) error {
			return setMetricsConsent(cmd, args[0])
		},
	}
}
