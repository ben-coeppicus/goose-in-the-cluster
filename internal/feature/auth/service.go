// Package auth implements identity for the operator (FR-83–89): local-bound
// join codes, host keys, read-only view/instructor tokens, bearer-token
// resolution, rotation, and the optional OIDC flow. Tokens are stored hashed;
// the raw token is returned once and kept in the client's OS keychain.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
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

// --- OIDC (FR-83, optional) ---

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

func ptrPlayer(p api.Player) *api.Player { return &p }
