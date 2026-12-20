package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
)

// newDaemonCommand is the hidden entry point for the player-side background
// process (FR-5): joining a session re-execs goose as this daemon, which serves
// the /local API and goose-player on localhost. This milestone serves the local
// provisioning surface; the operator proxy and live sync arrive with the full
// daemon.
func newDaemonCommand() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:    "daemon",
		Short:  "Run the goose background process (serves goose-player + /local on localhost)",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			deps, err := buildProvisionDeps(cmd)
			if err != nil {
				return err
			}
			defer func() { _ = deps.st.Close() }()

			srv := daemon.NewServer(daemon.Deps{
				Provision: deps.svc, Store: deps.st, Version: buildinfo.Version,
			})
			httpServer := &http.Server{
				Addr:              addr,
				Handler:           srv.Router(),
				ReadHeaderTimeout: 10 * time.Second,
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			errCh := make(chan error, 1)
			go func() {
				loggerFrom(cmd).Info("goose daemon listening", "addr", addr)
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "goose-player + local API on http://%s\n", addr)
				if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					errCh <- err
				}
			}()
			select {
			case <-ctx.Done():
				shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				return httpServer.Shutdown(shutdownCtx)
			case err := <-errCh:
				return err
			}
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:7777", "localhost address the daemon binds to")
	return cmd
}
