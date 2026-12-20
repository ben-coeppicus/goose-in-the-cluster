package daemon

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Sessions) activeAttached() (*attached, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return nil, apperr.New(503, "no-session", "no active session; join one first")
	}
	return s.active, nil
}

// RefreshToken rotates the active session's bearer token and stores it.
func (s *Sessions) RefreshToken(ctx context.Context) (api.TokenResponse, error) {
	a, err := s.activeAttached()
	if err != nil {
		return api.TokenResponse{}, err
	}
	tr, err := a.client.Refresh(ctx)
	if err != nil {
		return api.TokenResponse{}, wrapOpErr(err)
	}
	s.storeToken(a, tr)
	return tr, nil
}

// storeToken persists a fresh token (and its expiry/host flag) for a.
func (s *Sessions) storeToken(a *attached, tr api.TokenResponse) {
	if tr.Token == "" {
		return
	}
	_ = s.d.Keychain.Set(tokenKey(a.info.SessionID), tr.Token)
	isHost := tr.Principal == api.PrincipalHost
	s.mu.Lock()
	if tr.ExpiresAt != nil {
		a.expiresAt = *tr.ExpiresAt
	}
	a.info.IsHost = isHost
	s.mu.Unlock()
	_ = s.d.Store.Q.SetLocalSessionHost(context.Background(), localgen.SetLocalSessionHostParams{
		IsHost: b2i(isHost), LastSeenAt: now(), SessionID: a.info.SessionID})
}

// TransferHost hands the host role to playerID. When the operator returns a
// token for this player (we became or remain host) it replaces the keychain
// token; if we gave the role away we refresh to our demoted token.
func (s *Sessions) TransferHost(ctx context.Context, playerID string) error {
	a, err := s.activeAttached()
	if err != nil {
		return err
	}
	tr, err := a.client.TransferHost(ctx, playerID)
	if err != nil {
		return wrapOpErr(err)
	}
	if tr.Player != nil && tr.Player.Id == a.info.PlayerID {
		s.storeToken(a, tr)
		return nil
	}
	if playerID != a.info.PlayerID {
		if nt, rerr := a.client.Refresh(ctx); rerr == nil {
			s.storeToken(a, nt)
		}
	}
	return nil
}

// RotateJoinCode rotates the join code (existing tokens keep working) and
// remembers the new code for /local/state.
func (s *Sessions) RotateJoinCode(ctx context.Context) (api.JoinCodeResult, error) {
	a, err := s.activeAttached()
	if err != nil {
		return api.JoinCodeResult{}, err
	}
	res, err := a.client.RotateJoinCode(ctx)
	if err != nil {
		return api.JoinCodeResult{}, wrapOpErr(err)
	}
	s.mu.Lock()
	a.joinCode = res.JoinCode
	s.mu.Unlock()
	return res, nil
}

// EndSession ends the active session locally as if the operator reported
// session.ended: merge progression, clear the token, dispose the cluster.
func (s *Sessions) EndSession() {
	if a, err := s.activeAttached(); err == nil {
		s.endSession(a, "ended by player")
	}
}
