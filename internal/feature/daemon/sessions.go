package daemon

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// tokenKey is the keychain key of a session's bearer token (FR-89).
func tokenKey(sessionID string) string { return "session-token-" + sessionID }

// attached is the one session the daemon is currently live on.
type attached struct {
	info       SessionInfo
	client     *opclient.Client
	cancel     context.CancelFunc
	tunnelStop func()
	conn       api.LocalStateConnection
	expiresAt  time.Time
	joinCode   string
	endOnce    sync.Once
}

// Sessions manages the player's sessions: join, seat hold and auto-rejoin,
// the live SSE connection, token upkeep, and session-end cleanup.
type Sessions struct {
	d    Deps
	log  *slog.Logger
	base context.Context
	stop context.CancelFunc
	wg   sync.WaitGroup

	profMu sync.Mutex // serialises local profile read-modify-write
	mu     sync.Mutex
	active *attached
}

func newSessions(d Deps, log *slog.Logger) *Sessions {
	base, stop := context.WithCancel(context.Background())
	return &Sessions{d: d, log: log, base: base, stop: stop}
}

// Start begins seamless auto-rejoin of the held seat in the background and
// ties the manager's lifetime to ctx.
func (s *Sessions) Start(ctx context.Context) {
	context.AfterFunc(ctx, s.Stop)
	s.wg.Go(func() { s.Resume(s.base) })
}

// Stop ends the live connection and tunnels and waits for workers.
func (s *Sessions) Stop() {
	s.stop()
	s.detach()
	s.wg.Wait()
}

// Active returns the live session, if any.
func (s *Sessions) Active() (SessionInfo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return SessionInfo{}, false
	}
	return s.active.info, true
}

// target returns the active operator URL and current token for the proxy.
func (s *Sessions) target() (baseURL, token string, ok bool) {
	s.mu.Lock()
	a := s.active
	s.mu.Unlock()
	if a == nil {
		return "", "", false
	}
	tok, _ := s.d.Keychain.Get(tokenKey(a.info.SessionID))
	return a.client.BaseURL(), tok, true
}

// List returns every session this machine knows about, newest first.
func (s *Sessions) List(ctx context.Context) ([]api.LocalSessionRef, error) {
	rows, err := s.d.Store.Q.ListLocalSessions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]api.LocalSessionRef, 0, len(rows))
	for _, r := range rows {
		out = append(out, sessionRef(r))
	}
	return out, nil
}

func sessionRef(r localgen.LocalSession) api.LocalSessionRef {
	ref := api.LocalSessionRef{
		SessionId: r.SessionID, OperatorUrl: r.OperatorUrl, Ended: r.Ended != 0,
		JoinedAt: parseTime(r.JoinedAt), LastSeenAt: parseTime(r.LastSeenAt),
	}
	if r.Name != "" {
		n := r.Name
		ref.Name = &n
	}
	return ref
}

func infoFromRow(r localgen.LocalSession) SessionInfo {
	return SessionInfo{
		SessionID: r.SessionID, PlayerID: r.PlayerID, OperatorURL: r.OperatorUrl,
		DisplayName: r.DisplayName, KubeconfigPath: r.KubeconfigPath,
		ProvisionJobID: r.ProvisionJobID, IsHost: r.IsHost != 0,
	}
}

// attach makes (info, client) the live session and starts its workers.
func (s *Sessions) attach(info SessionInfo, client *opclient.Client, exp time.Time, tunnelStop func()) *attached {
	s.detach()
	ctx, cancel := context.WithCancel(s.base)
	a := &attached{
		info: info, client: client, cancel: cancel, tunnelStop: tunnelStop,
		conn: api.Reconnecting, expiresAt: exp,
	}
	s.mu.Lock()
	s.active = a
	s.mu.Unlock()
	s.wg.Go(func() { s.runLive(ctx, a) })
	s.wg.Go(func() { s.maintain(ctx, a) })
	return a
}

// detach stops the live session's workers and tunnel without ending the seat.
func (s *Sessions) detach() {
	s.mu.Lock()
	a := s.active
	s.active = nil
	s.mu.Unlock()
	if a == nil {
		return
	}
	a.cancel()
	if a.tunnelStop != nil {
		a.tunnelStop()
	}
}

func (s *Sessions) isActive(a *attached) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active == a
}

// sessionClient builds a client for a stored session whose token is read from
// the keychain on every request, so refreshes apply immediately.
func (s *Sessions) sessionClient(baseURL, sessionID string) (*opclient.Client, error) {
	return opclient.NewClient(baseURL, opclient.TokenFunc(func(context.Context) (string, error) {
		tok, err := s.d.Keychain.Get(tokenKey(sessionID))
		if err != nil {
			return "", nil // unauthenticated; the operator will answer 401
		}
		return tok, nil
	}))
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
