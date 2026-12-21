// Package cli implements the goose command line (FR-93): scriptable commands,
// plus a guided launcher when a bare `goose` runs on a terminal. Cobra drives
// the commands, Viper-backed config and the Charm logger are wired in the root
// command's persistent pre-run.
package cli

import (
	charmlog "charm.land/log/v2"
	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/log"
)

// NewRootCommand builds the goose root command with all subcommands.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "goose",
		Short: "GOOSE — In the Cluster: a Kubernetes adventure game",
		Long: "GOOSE — In the Cluster.\n\n" +
			"A story-driven adventure game that teaches Kubernetes and DevSecOps\n" +
			"on a real cluster. The goose did it. Probably.\n\n" +
			"Configuration: flags > GOOSE_* environment > " +
			"~/.config/goose/config.yaml > defaults.",
		SilenceUsage: true,
		RunE:         rootAction,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				// `goose config ...` must stay usable to repair a broken config,
				// and so must a bare `goose` (help, or the launcher that offers the repair).
				if !underConfig(cmd) && cmd.Parent() != nil {
					return err
				}
				cliui.Warn(cmd.ErrOrStderr(), "%v", err)
				cfg = &config.Config{Log: config.LogConfig{Level: "info", Format: "json"}}
			} else if !underConfig(cmd) && cmd.Parent() != nil {
				warnUnknown(cmd)
			}
			logger, err := log.New(log.Options{
				Level:  cfg.Log.Level,
				Format: cfg.Log.Format,
			})
			if err != nil {
				return err
			}
			cmd.SetContext(charmlog.WithContext(cmd.Context(), logger))
			return nil
		},
	}

	root.PersistentFlags().String("config", "", "config file (default ~/.config/goose/config.yaml)")
	root.PersistentFlags().String("log-level", "", "log level: debug, info, warn, error (default info)")
	root.PersistentFlags().String("session", "", "act on this local session id (default: the newest active session)")
	root.PersistentFlags().String("log-format", "", "log format: json, text, logfmt (default json)")

	root.AddCommand(
		newVersionCommand(),
		newConfigCommand(),
		newSessionCommand(),
		newDoctorCommand(),
		newOperatorCommand(),
		newContentCommand(),
		newMetricsCommand(),
		newDaemonCommand(),
		newHostCommand(),
	)
	return root
}

// Execute runs the goose CLI.
func Execute() error {
	return NewRootCommand().Execute()
}

// loggerFrom retrieves the logger stored by the root command's pre-run.
func loggerFrom(cmd *cobra.Command) *charmlog.Logger {
	return charmlog.FromContext(cmd.Context())
}

// underConfig reports whether cmd is `goose config` or one of its children.
func underConfig(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		if c.Name() == "config" && c.Parent() != nil && c.Parent().Parent() == nil {
			return true
		}
	}
	return false
}
