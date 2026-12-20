package cli

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
)

// newDaemonCommand runs the player-side background process (FR-5): the /local
// API, the operator proxy and goose-player on localhost. `goose session join`
// starts it detached; run it by hand to keep it in the foreground.
func newDaemonCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "daemon",
		Short: "Run the goose background process (serves goose-player + /local on localhost)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			addr, err := daemonAddr(cmd)
			if err != nil {
				return err
			}
			return withDeps(cmd, func(d *deps) error { return runDaemon(cmd, d, addr) })
		},
	}
	cmd.Flags().String("addr", "", "localhost address to bind (default: daemon.addr, 127.0.0.1:7777)")
	cmd.AddCommand(newDaemonStatusCommand(), newDaemonStopCommand())
	return cmd
}

// runDaemon serves until SIGINT/SIGTERM, then shuts down gracefully.
func runDaemon(cmd *cobra.Command, d *deps, addr string) error {
	if daemonUp(cmd.Context(), addr) {
		return fmt.Errorf("a goose daemon is already running on %s (stop it with `goose daemon stop`)", addr)
	}
	if err := writePID(d.dataDir, os.Getpid()); err != nil {
		return err
	}
	defer removePID(d.dataDir)

	srv := daemon.NewServer(d.daemonDeps(cmd))
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	loggerFrom(cmd).Info("goose daemon listening", "addr", addr)
	cliui.Success(cmd.OutOrStdout(), "goose-player + local API on http://%s", addr)
	if err := srv.Run(ctx, addr); err != nil && !errors.Is(err, os.ErrClosed) {
		return err
	}
	return nil
}

func newDaemonStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Report whether the daemon is running",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			addr, err := daemonAddr(cmd)
			if err != nil {
				return err
			}
			if daemonUp(cmd.Context(), addr) {
				cliui.Success(cmd.OutOrStdout(), "daemon is running on http://%s", addr)
				return nil
			}
			cliui.Warn(cmd.OutOrStdout(), "daemon is not running (start it with `goose daemon` or join a session)")
			return nil
		},
	}
}

func newDaemonStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the background daemon (your seat is held; it resumes on next start)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			l, err := config.DataDir()
			if err != nil {
				return err
			}
			stopped, err := daemonCtl.stop(cmd.Context(), l)
			if err != nil {
				return err
			}
			if !stopped {
				cliui.Muted(cmd.OutOrStdout(), "daemon was not running")
				return nil
			}
			cliui.Success(cmd.OutOrStdout(), "daemon stopped")
			return nil
		},
	}
}
