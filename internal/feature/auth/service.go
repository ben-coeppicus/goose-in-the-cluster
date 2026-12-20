// Package auth implements identity for the operator (FR-83–89): local-bound
// join codes, host keys, read-only view/instructor tokens, bearer-token
// resolution, rotation, and the optional OIDC flow. Tokens are stored hashed;
// the raw token is returned once and kept in the client's OS keychain.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/players"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// tokenTTL is the default bearer-token lifetime; clients rotate via /auth/refresh.
const tokenTTL = 24 * time.Hour

// Service resolves and issues bearer tokens and seats players.
type Service struct {
	st         *store.Store
	bus        *events.Bus
	oidcCfg    config.OIDCConfig
	oidcSecret string

	providerOnce sync.Once
	provider     *oidc.Provider
	providerErr  error
}

// New builds the auth service. oidcSecret comes from the environment (a secret,
// never the config file).
func New(st *store.Store, bus *events.Bus, oidcCfg config.OIDCConfig, oidcSecret string) *Service {
	return &Service{st: st, bus: bus, oidcCfg: oidcCfg, oidcSecret: oidcSecret}
}

// Authenticate resolves a raw bearer token to a principal.
func (s *Service) Authenticate(ctx context.Context, token string) (httpx.Principal, error) {
	hash := hashToken(token)
	row, err := s.st.Q.GetToken(ctx, hash)
	if err != nil {
		return httpx.Principal{}, apperr.Unauthorized("invalid or revoked token")
	}
	if row.ExpiresAt != nil && *row.ExpiresAt != "" {
		if exp, perr := time.Parse(time.RFC3339, *row.ExpiresAt); perr == nil && time.Now().UTC().After(exp) {
			return httpx.Principal{}, apperr.Unauthorized("token expired")
		}
	}
	p := httpx.Principal{Kind: api.Principal(row.Principal), TokenHash: hash}
	if row.PlayerID != nil {
		p.PlayerID = *row.PlayerID
		if pl, perr := s.st.Q.GetPlayer(ctx, *row.PlayerID); perr == nil {
			p.RoleID = pl.Role
		}
	}
	return p, nil
}

// Config returns the public auth configuration.
func (s *Service) Config(ctx context.Context) (api.AuthConfig, error) {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.AuthConfig{}, apperr.Wrap(err)
	}
	mode := api.IdentityModeLocal
	cfg := api.AuthConfig{IdentityMode: mode, SessionName: &sess.Name}
	if s.oidcCfg.Issuer != "" {
		cfg.IdentityMode = api.IdentityModeOidc
		cfg.Oidc = &api.OidcConfig{Issuer: s.oidcCfg.Issuer, ClientId: s.oidcCfg.ClientID}
	}
	return cfg, nil
}

// Join exchanges a join code for a player token, seating or re-attaching a
// player (FR-77/85).
func (s *Service) Join(ctx context.Context, req api.JoinRequest) (api.TokenResponse, error) {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}
	if sess.Phase == string(api.SessionPhaseEnded) {
		return api.TokenResponse{}, apperr.New(http.StatusGone, apperr.CodeGone, "session has ended")
	}
	if req.Code != sess.JoinCode {
		return api.TokenResponse{}, apperr.Unauthorized("invalid join code")
	}

	var pl storegen.Player
	if req.PlayerId != nil {
		if existing, gerr := s.st.Q.GetPlayer(ctx, *req.PlayerId); gerr == nil {
			// Re-attach the held seat: restore connection, keep state and role.
			now := time.Now().UTC().Format(time.RFC3339)
			if uerr := s.st.Q.SetPlayerConnection(ctx, storegen.SetPlayerConnectionParams{
				Connection: "online", LastSeenAt: now, ID: existing.ID,
			}); uerr != nil {
				return api.TokenResponse{}, apperr.Wrap(uerr)
			}
			existing.Connection = "online"
			pl = existing
		}
	}
	if pl.ID == "" {
		pl, err = s.createPlayer(ctx, deref(req.DisplayName), "")
		if err != nil {
			return api.TokenResponse{}, err
		}
	}

	token, exp, err := s.issue(ctx, api.PrincipalPlayer, &pl.ID, "", nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	s.emitJoined(ctx, pl)
	badges := s.badges(ctx, pl.ID)
	return api.TokenResponse{
		Token: token, Principal: api.PrincipalPlayer,
		Player: ptrPlayer(players.ToPlayer(pl, badges)), ExpiresAt: exp,
	}, nil
}

// Host exchanges the host key for a host token.
func (s *Service) Host(ctx context.Context, req api.HostAuthRequest) (api.TokenResponse, error) {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}
	if hashToken(req.HostKey) != sess.HostKeyHash {
		return api.TokenResponse{}, apperr.Unauthorized("invalid host key")
	}
	token, exp, err := s.issue(ctx, api.PrincipalHost, nil, "host", nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	return api.TokenResponse{Token: token, Principal: api.PrincipalHost, ExpiresAt: exp}, nil
}

// IssueHostTokenForPlayer issues a host token bound to a player seat (used by
// host transfer). The seat keeps its player identity and gains host controls.
func (s *Service) IssueHostTokenForPlayer(ctx context.Context, playerID string) (api.TokenResponse, error) {
	pl, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.TokenResponse{}, apperr.NotFound("player-not-found", "no such player")
	}
	token, exp, err := s.issue(ctx, api.PrincipalHost, &pl.ID, "host", nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	return api.TokenResponse{
		Token: token, Principal: api.PrincipalHost,
		Player: ptrPlayer(players.ToPlayer(pl, s.badges(ctx, pl.ID))), ExpiresAt: exp,
	}, nil
}

// CreateViewToken issues a read-only view or instructor token (host-only).
func (s *Service) CreateViewToken(ctx context.Context, req api.ViewTokenRequest) (api.TokenResponse, error) {
	kind := api.PrincipalView
	if req.Principal != nil {
		kind = api.Principal(*req.Principal)
	}
	if kind != api.PrincipalView && kind != api.PrincipalInstructor {
		return api.TokenResponse{}, apperr.BadRequest(apperr.CodeInvalidRequest, "principal must be view or instructor")
	}
	token, exp, err := s.issue(ctx, kind, nil, deref(req.Label), req.ExpiresAt)
	if err != nil {
		return api.TokenResponse{}, err
	}
	return api.TokenResponse{Token: token, Principal: kind, ExpiresAt: exp}, nil
}

// Revoke revokes the presented token.
func (s *Service) Revoke(ctx context.Context, tokenHash string) error {
	return apperr.Wrap(s.st.Q.RevokeToken(ctx, tokenHash))
}

// Refresh rotates the presented token, preserving principal and seat.
func (s *Service) Refresh(ctx context.Context, tokenHash string) (api.TokenResponse, error) {
	row, err := s.st.Q.GetToken(ctx, tokenHash)
	if err != nil {
		return api.TokenResponse{}, apperr.Unauthorized("invalid or revoked token")
	}
	if rerr := s.st.Q.RevokeToken(ctx, tokenHash); rerr != nil {
		return api.TokenResponse{}, apperr.Wrap(rerr)
	}
	token, exp, err := s.issue(ctx, api.Principal(row.Principal), row.PlayerID, row.Label, nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	resp := api.TokenResponse{Token: token, Principal: api.Principal(row.Principal), ExpiresAt: exp}
	if row.PlayerID != nil {
		if pl, perr := s.st.Q.GetPlayer(ctx, *row.PlayerID); perr == nil {
			resp.Player = ptrPlayer(players.ToPlayer(pl, s.badges(ctx, pl.ID)))
		}
	}
	return resp, nil
}

// issue creates a token row and returns the raw token plus its expiry.
func (s *Service) issue(ctx context.Context, kind api.Principal, playerID *string, label string, expiresAt *time.Time) (string, *time.Time, error) {
	token, err := newToken()
	if err != nil {
		return "", nil, apperr.Wrap(err)
	}
	exp := time.Now().UTC().Add(tokenTTL)
	if expiresAt != nil {
		exp = expiresAt.UTC()
	}
	expStr := exp.Format(time.RFC3339)
	if _, err := s.st.Q.CreateToken(ctx, storegen.CreateTokenParams{
		TokenHash: hashToken(token), Principal: string(kind), PlayerID: playerID,
		Label: label, ExpiresAt: &expStr, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return "", nil, apperr.Wrap(err)
	}
	return token, &exp, nil
}

func (s *Service) createPlayer(ctx context.Context, displayName, oidcSub string) (storegen.Player, error) {
	if strings.TrimSpace(displayName) == "" {
		displayName = randomName()
	}
	now := time.Now().UTC().Format(time.RFC3339)
	pl, err := s.st.Q.CreatePlayer(ctx, storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: displayName, Role: string(api.RoleIdIntern),
		Appearance: "", Language: "en", JoinedAt: now, LastSeenAt: now,
	})
	if err != nil {
		return storegen.Player{}, apperr.Wrap(err)
	}
	if oidcSub != "" {
		if err := s.st.Q.SetPlayerOIDCSub(ctx, storegen.SetPlayerOIDCSubParams{OidcSub: &oidcSub, ID: pl.ID}); err != nil {
			return storegen.Player{}, apperr.Wrap(err)
		}
	}
	return pl, nil
}

func (s *Service) emitJoined(ctx context.Context, pl storegen.Player) {
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "player.joined", Actor: pl.ID,
		Payload: api.PlayerJoinedPayload{Player: players.Summary(pl)},
	})
}

func (s *Service) badges(ctx context.Context, playerID string) []api.BadgeAward {
	rows, err := s.st.Q.ListBadgeAwards(ctx, playerID)
	if err != nil {
		return nil
	}
	out := make([]api.BadgeAward, 0, len(rows))
	for _, r := range rows {
		out = append(out, api.BadgeAward{
			BadgeId: r.BadgeID, AwardedAt: parseTime(r.AwardedAt), RunId: r.RunID,
		})
	}
	return out
}

// --- OIDC (FR-83, optional) ---

func (s *Service) oidcProvider(ctx context.Context) (*oidc.Provider, error) {
	s.providerOnce.Do(func() {
		if s.oidcCfg.Issuer == "" {
			s.providerErr = apperr.New(http.StatusNotFound, apperr.CodeNotConfigured, "OIDC is not configured")
			return
		}
		p, err := oidc.NewProvider(ctx, s.oidcCfg.Issuer)
		if err != nil {
			s.providerErr = apperr.Wrap(fmt.Errorf("oidc discovery: %w", err))
			return
		}
		s.provider = p
	})
	return s.provider, s.providerErr
}

func (s *Service) oauthConfig(ctx context.Context, redirectURL string) (*oauth2.Config, *oidc.Provider, error) {
	p, err := s.oidcProvider(ctx)
	if err != nil {
		return nil, nil, err
	}
	if redirectURL == "" {
		redirectURL = s.oidcCfg.RedirectURL
	}
	return &oauth2.Config{
		ClientID:     s.oidcCfg.ClientID,
		ClientSecret: s.oidcSecret,
		Endpoint:     p.Endpoint(),
		RedirectURL:  redirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}, p, nil
}

// LoginURL starts the OIDC flow, returning the authorization URL and persisting
// the CSRF state/nonce.
func (s *Service) LoginURL(ctx context.Context, redirectURL string) (string, error) {
	cfg, _, err := s.oauthConfig(ctx, redirectURL)
	if err != nil {
		return "", err
	}
	state, err := newState()
	if err != nil {
		return "", apperr.Wrap(err)
	}
	nonce, err := newState()
	if err != nil {
		return "", apperr.Wrap(err)
	}
	if err := s.st.Q.CreateOIDCState(ctx, storegen.CreateOIDCStateParams{
		State: state, Nonce: nonce, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return "", apperr.Wrap(err)
	}
	return cfg.AuthCodeURL(state, oidc.Nonce(nonce)), nil
}

// Callback completes the OIDC flow and seats the player by subject.
func (s *Service) Callback(ctx context.Context, code, state, redirectURL string) (api.TokenResponse, error) {
	st, err := s.st.Q.GetOIDCState(ctx, state)
	if err != nil {
		return api.TokenResponse{}, apperr.Unauthorized("invalid or expired OIDC state")
	}
	_ = s.st.Q.DeleteOIDCState(ctx, state)
	cfg, provider, err := s.oauthConfig(ctx, redirectURL)
	if err != nil {
		return api.TokenResponse{}, err
	}
	oauthToken, err := cfg.Exchange(ctx, code)
	if err != nil {
		return api.TokenResponse{}, apperr.Unauthorized("OIDC code exchange failed")
	}
	rawID, ok := oauthToken.Extra("id_token").(string)
	if !ok {
		return api.TokenResponse{}, apperr.Unauthorized("OIDC response missing id_token")
	}
	verifier := provider.Verifier(&oidc.Config{ClientID: s.oidcCfg.ClientID})
	idToken, err := verifier.Verify(ctx, rawID)
	if err != nil {
		return api.TokenResponse{}, apperr.Unauthorized("OIDC id_token verification failed")
	}
	if idToken.Nonce != st.Nonce {
		return api.TokenResponse{}, apperr.Unauthorized("OIDC nonce mismatch")
	}
	var claims struct {
		Sub  string `json:"sub"`
		Name string `json:"name"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}

	pl, err := s.st.Q.GetPlayerByOIDCSub(ctx, &claims.Sub)
	if err != nil {
		if pl, err = s.createPlayer(ctx, claims.Name, claims.Sub); err != nil {
			return api.TokenResponse{}, err
		}
		s.emitJoined(ctx, pl)
	} else {
		now := time.Now().UTC().Format(time.RFC3339)
		_ = s.st.Q.SetPlayerConnection(ctx, storegen.SetPlayerConnectionParams{
			Connection: "online", LastSeenAt: now, ID: pl.ID,
		})
	}
	token, exp, err := s.issue(ctx, api.PrincipalPlayer, &pl.ID, "", nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	return api.TokenResponse{
		Token: token, Principal: api.PrincipalPlayer,
		Player: ptrPlayer(players.ToPlayer(pl, s.badges(ctx, pl.ID))), ExpiresAt: exp,
	}, nil
}

// Middleware resolves the bearer token (or ?token= for SSE) into the request
// context. Missing tokens yield an anonymous principal; invalid tokens 401.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			next.ServeHTTP(w, r)
			return
		}
		p, err := s.Authenticate(r.Context(), token)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(httpx.WithPrincipal(r.Context(), p)))
	})
}

func bearerToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	// EventSource clients cannot set headers; allow ?token= on localhost/tunnel.
	return r.URL.Query().Get("token")
}

func randomName() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return "Goose-" + base64.RawURLEncoding.EncodeToString(b)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ptrPlayer(p api.Player) *api.Player { return &p }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
