package daemon

import (
	"context"
	"errors"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
)

// Resume re-attaches the most recent unfinished session using the stored
// token (seamless auto-rejoin, FR-77). It refreshes the token; an expired or
// revoked token ends the session locally. When the operator is unreachable it
// still attaches and lets the live loop keep retrying (reconnecting state).
func (s *Sessions) Resume(ctx context.Context) {
	if s.d.Store == nil || s.d.Keychain == nil {
		return
	}
	rows, err := s.d.Store.Q.ListActiveLocalSessions(ctx)
	if err != nil {
		s.log.Warn("resume: list sessions", "err", err)
		return
	}
	for _, row := range rows {
		info := infoFromRow(row)
		url, stop := info.OperatorURL, func() {}
		client, err := s.sessionClient(url, info.SessionID)
		if err != nil {
			continue
		}
		tr, err := client.Refresh(ctx)
		if opclient.IsTransport(err) && s.d.Tunneler != nil {
			if nurl, nstop, terr := s.d.Tunneler.Tunnel(ctx); terr == nil {
				url, stop = nurl, nstop
				info.OperatorURL = nurl
				_ = s.d.Store.Q.SetLocalSessionOperatorURL(ctx, localgen.SetLocalSessionOperatorURLParams{
					OperatorUrl: nurl, LastSeenAt: now(), SessionID: info.SessionID})
				client, _ = s.sessionClient(nurl, info.SessionID)
				tr, err = client.Refresh(ctx)
			}
		}
		var exp time.Time
		switch {
		case err == nil:
			_ = s.d.Keychain.Set(tokenKey(info.SessionID), tr.Token)
			if tr.ExpiresAt != nil {
				exp = *tr.ExpiresAt
			}
		case opclient.IsUnauthorized(err), opclient.IsNotFound(err):
			s.log.Info("resume: session no longer joinable", "session", info.SessionID)
			s.finishLocal(ctx, info.SessionID)
			stop()
			continue
		case errors.Is(err, context.Canceled):
			stop()
			return
		default:
			s.log.Warn("resume: operator unreachable, will keep retrying", "session", info.SessionID, "err", err)
		}
		s.attach(info, client, exp, stop)
		return
	}
}
