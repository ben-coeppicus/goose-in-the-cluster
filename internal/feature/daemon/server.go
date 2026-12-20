// Package daemon is the player-side background process (FR-5). It serves the
// /local API and the goose-player site on localhost, proxies the operator API
// 1:1 with the player's token injected, keeps the player live over SSE,
// auto-rejoins held seats, and persists the local-bound profile (FR-83/84).
package daemon

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"time"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/web"
)

// Deps are the daemon's dependencies. Every interface is optional; absent
// ones make the matching endpoints answer 503 not-configured.
type Deps struct {
	Provision   *provisionfeat.Service
	Store       *localstore.Store
	Keychain    *keychain.Keychain
	Version     string
	Deployer    OperatorDeployer
	Readiness   ReadinessChecker
	Tunneler    Tunneler
	Credentials CredentialFetcher
	Disposer    ClusterDisposer
	Logger      *slog.Logger

	// MaintenanceInterval is how often token refresh and progression merge run
	// (default 1m; negative disables). Progression merges every 5th tick.
	MaintenanceInterval time.Duration
}

// Server serves the local API and goose-player on localhost.
type Server struct {
	d        Deps
	log      *slog.Logger
	player   fs.FS
	sessions *Sessions
	ready    readinessCache
}

// NewServer builds the daemon server.
func NewServer(d Deps) *Server {
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	s := &Server{d: d, log: d.Logger, player: web.Player()}
	s.sessions = newSessions(d, s.log)
	return s
}

// Sessions exposes session management (join, active session, host helpers)
// for the CLI.
func (s *Server) Sessions() *Sessions { return s.sessions }

// Run listens on addr and serves until ctx is cancelled, then shuts down
// gracefully (stopping the live connection and tunnels).
func (s *Server) Run(ctx context.Context, addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return s.Serve(ctx, ln)
}

// Serve is Run on an existing listener.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	hs := &http.Server{Handler: s.Router(), ReadHeaderTimeout: 10 * time.Second}
	s.sessions.Start(ctx)
	errc := make(chan error, 1)
	go func() { errc <- hs.Serve(ln) }()
	select {
	case err := <-errc:
		s.sessions.Stop()
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.sessions.Stop()
	if err := hs.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
