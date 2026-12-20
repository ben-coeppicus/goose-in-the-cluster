package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
)

func newConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect and edit local goose settings, tokens and profile",
		Long: "Inspect and edit local goose settings.\n\n" +
			"Precedence: flags > GOOSE_* environment > config file > defaults.\n" +
			"Run `goose config list` to see every key with its source, and\n" +
			"`goose config describe KEY` for its type, allowed values and default.",
	}
	cmd.AddCommand(
		newConfigGetCommand(),
		newConfigSetCommand(),
		newConfigUnsetCommand(),
		newConfigListCommand(),
		newConfigDescribeCommand(),
		newConfigEditCommand(),
		newConfigPathCommand(),
		newConfigSetTokenCommand(),
		newConfigTokensCommand(),
		newConfigProfileCommand(),
		newConfigLanguageCommand(),
		newConfigMetricsCommand(),
	)
	return cmd
}

func newConfigGetCommand() *cobra.Command {
	var showSource, reveal bool
	cmd := &cobra.Command{
		Use:               "get KEY",
		Short:             "Print the effective value of a setting (flags > env > file > defaults)",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeConfigKeys(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			e, err := config.EntryFor(cmd.Flags(), args[0])
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if !showSource {
				_, err = fmt.Fprintln(out, e.DisplayValue(reveal))
				return err
			}
			_, err = fmt.Fprintf(out, "%s\t(%s)\n", e.DisplayValue(reveal), sourceLabel(e))
			return err
		},
	}
	cmd.Flags().BoolVar(&showSource, "show-source", false, "also print where the value comes from (flag, env, file or default)")
	cmd.Flags().BoolVar(&reveal, "reveal", false, "print secret values in clear")
	return cmd
}

// sourceLabel renders "file: /path", "env: GOOSE_X", "flag: --x" or "default".
func sourceLabel(e config.Entry) string {
	if e.Origin == "" {
		return string(e.Source)
	}
	return fmt.Sprintf("%s: %s", e.Source, e.Origin)
}

func newConfigSetCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "set KEY VALUE",
		Short:             "Validate and persist a setting to the config file",
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: completeConfigSet,
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value := args[0], args[1]
			before, err := config.EntryFor(cmd.Flags(), key)
			if err != nil {
				return err
			}
			if _, err := config.SetOld(cmd.Flags(), key, value); err != nil {
				return err
			}
			loggerFrom(cmd).Debug("config updated", "key", key)
			out := cmd.OutOrStdout()
			cliui.Success(out, "%s: %s -> %s", key, quoteEmpty(before.DisplayValue(false)), quoteEmpty(config.Redact(key, value)))
			after, err := config.EntryFor(cmd.Flags(), key)
			if err == nil && after.Source != config.SourceFile {
				cliui.Warn(out, "%s is still overridden by %s; the saved value applies once that is removed.", key, after.Origin)
			}
			warnUnknown(cmd)
			return nil
		},
	}
}

func newConfigUnsetCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "unset KEY",
		Short:             "Remove a setting from the config file (the default applies again)",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeConfigKeys(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			spec, ok := config.Lookup(args[0])
			if !ok {
				return config.ValidateKey(args[0])
			}
			old, err := config.UnsetOld(cmd.Flags(), args[0])
			if err != nil {
				return err
			}
			cliui.Success(cmd.OutOrStdout(), "%s: %s -> %s (default)", args[0],
				quoteEmpty(config.Redact(args[0], old)), quoteEmpty(spec.Default))
			return nil
		},
	}
}

func newConfigPathCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the config file path in effect",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.Path(cmd.Flags())
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
			return err
		},
	}
}

// quoteEmpty makes empty values visible in "old -> new" lines.
func quoteEmpty(s string) string {
	if s == "" {
		return `""`
	}
	return s
}

// warnUnknown prints a did-you-mean warning for each unknown file key.
func warnUnknown(cmd *cobra.Command) {
	unknown, err := config.Unknown(cmd.Flags())
	if err != nil {
		return
	}
	for _, u := range unknown {
		msg := fmt.Sprintf("unknown key %q in config file", u.Key)
		if u.Suggestion != "" {
			msg += fmt.Sprintf(" (did you mean %q?)", u.Suggestion)
		}
		cliui.Warn(cmd.ErrOrStderr(), "%s", strings.TrimSpace(msg))
	}
}
