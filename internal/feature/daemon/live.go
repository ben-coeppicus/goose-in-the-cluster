package daemon

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// setConn records the live connection state exposed via /local/state.
func (s *Sessions) setConn(a *attached, c api.LocalStateConnection) {
	s.mu.Lock()
	a.conn = c
	s.mu.Unlock()
}

// runLive keeps the operator SSE stream open for the session: it tracks the
// connection state, resumes with the stored Last-Event-ID, refreshes an
// expired token, and ends the session on session.ended (or when the operator
// reports the session gone).
func (s *Sessions) runLive(ctx context.Context, a *attached) {
	id := a.info.SessionID
	last := ""
	if row, err := s.d.Store.Q.GetLocalSession(ctx, id); err == nil {
		last = row.LastEventID
	}
	for ctx.Err() == nil {
		err := a.client.SubscribeEvents(ctx, last, func(m opclient.Message) {
			if m.ID != "" {
				last = m.ID
				_ = s.d.Store.Q.SetLocalSessionLastEvent(ctx, localgen.SetLocalSessionLastEventParams{
					LastEventID: m.ID, LastSeenAt: now(), SessionID: id})
			}
			if m.Event == string(api.EventTypeSessionEnded) {
				s.wg.Go(func() { s.endSession(a, "session.ended") })
			}
		}, opclient.WithStateHook(func(st opclient.ConnState) {
			if st == opclient.StateConnected {
				s.setConn(a, api.Connected)
			} else {
				s.setConn(a, api.Reconnecting)
			}
		}))
		switch {
		case err == nil || ctx.Err() != nil:
			return
		case opclient.IsUnauthorized(err):
			if _, rerr := s.RefreshToken(ctx); rerr != nil {
				s.log.Warn("live: token refresh failed", "err", rerr)
				s.setConn(a, api.Offline)
				s.sleep(ctx, 5*time.Second)
			}
		case opclient.StatusOf(err) == 404 || opclient.StatusOf(err) == 410:
			s.endSession(a, "operator reports session gone")
			return
		default:
			s.setConn(a, api.Reconnecting)
			s.sleep(ctx, 2*time.Second)
		}
	}
}

func (s *Sessions) sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// endSession finalises a session once: merge progression into the local
// profile (it must survive teardown), mark it ended, drop the token, run the
// cluster-disposal hook (FR-78), and stop the live connection.
func (s *Sessions) endSession(a *attached, reason string) {
	a.endOnce.Do(func() {
		s.log.Info("session ended", "session", a.info.SessionID, "reason", reason)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		if err := s.mergeSession(ctx, a.client); err != nil {
			s.log.Warn("merge progression on end", "err", err)
		}
		cancel()
		s.finishLocal(context.Background(), a.info.SessionID)
		if s.isActive(a) {
			s.detach()
		}
		if s.d.Disposer != nil {
			dctx, dcancel := context.WithTimeout(context.Background(), 20*time.Minute)
			defer dcancel()
			if err := s.d.Disposer.DisposeCluster(dctx, a.info); err != nil {
				s.log.Error("dispose cluster", "session", a.info.SessionID, "err", err)
			}
		}
	})
}

// finishLocal marks a session ended in the store and removes its token.
func (s *Sessions) finishLocal(ctx context.Context, sessionID string) {
	_ = s.d.Store.Q.EndLocalSession(ctx, localgen.EndLocalSessionParams{LastSeenAt: now(), SessionID: sessionID})
	_ = s.d.Keychain.Delete(tokenKey(sessionID))
}
