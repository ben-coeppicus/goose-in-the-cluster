package apiserver

import (
	"net/http"
	"net/url"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// GetAuthConfig returns the public auth configuration.
func (s *Server) GetAuthConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.auth.Config(r.Context())
	httpx.Respond(w, http.StatusOK, cfg, err)
}

// JoinSession exchanges a join code for a player token.
func (s *Server) JoinSession(w http.ResponseWriter, r *http.Request) {
	var req api.JoinRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	resp, err := s.auth.Join(r.Context(), req)
	httpx.Respond(w, http.StatusOK, resp, err)
}

// AuthenticateHost exchanges the host key for a host token.
func (s *Server) AuthenticateHost(w http.ResponseWriter, r *http.Request) {
	var req api.HostAuthRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	resp, err := s.auth.Host(r.Context(), req)
	httpx.Respond(w, http.StatusOK, resp, err)
}

// CreateViewToken issues a read-only view/instructor token (host).
func (s *Server) CreateViewToken(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.ViewTokenRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	resp, err := s.auth.CreateViewToken(r.Context(), req)
	httpx.Respond(w, http.StatusCreated, resp, err)
}

// RevokeToken revokes the presented token.
func (s *Server) RevokeToken(w http.ResponseWriter, r *http.Request) {
	p := httpx.GetPrincipal(r.Context())
	if p.TokenHash == "" {
		httpx.WriteError(w, apperr.Unauthorized("no token presented"))
		return
	}
	err := s.auth.Revoke(r.Context(), p.TokenHash)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

// RefreshToken rotates the presented bearer token.
func (s *Server) RefreshToken(w http.ResponseWriter, r *http.Request) {
	p := httpx.GetPrincipal(r.Context())
	if p.TokenHash == "" {
		httpx.WriteError(w, apperr.Unauthorized("no token presented"))
		return
	}
	resp, err := s.auth.Refresh(r.Context(), p.TokenHash)
	httpx.Respond(w, http.StatusOK, resp, err)
}

// OidcLogin starts the optional OIDC flow, returning the authorization URL.
func (s *Server) OidcLogin(w http.ResponseWriter, r *http.Request, params api.OidcLoginParams) {
	url, err := s.auth.LoginURL(r.Context(), callbackURL(r, ptr.Deref(params.RedirectUri)))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, api.OidcLoginRedirect{AuthorizationUrl: url})
}

// OidcCallback completes the OIDC login and seats the player.
func (s *Server) OidcCallback(w http.ResponseWriter, r *http.Request, params api.OidcCallbackParams) {
	resp, err := s.auth.Callback(r.Context(), params.Code, params.State, callbackURL(r, ptr.Deref(params.RedirectUri)))
	httpx.Respond(w, http.StatusOK, resp, err)
}

// redirectURL is callbackURL reading redirect_uri straight from the query.
func redirectURL(r *http.Request) string {
	return callbackURL(r, r.URL.Query().Get("redirect_uri"))
}

// callbackURL derives the OIDC callback URL. Native clients (goose
// CLI/daemon) may pass redirect_uri=<loopback URL> on both login and callback
// so the identity provider returns to their localhost listener; only http
// loopback targets are honored, anything else falls back to the operator's own
// callback.
func callbackURL(r *http.Request, redirectURI string) string {
	if u := loopbackRedirect(redirectURI); u != "" {
		return u
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host + "/api/v1/auth/oidc/callback"
}

func loopbackRedirect(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Fragment != "" {
		return ""
	}
	switch u.Hostname() {
	case "127.0.0.1", "localhost", "::1":
		return u.String()
	}
	return ""
}
