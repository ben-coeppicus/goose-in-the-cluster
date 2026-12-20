package daemon

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// proxyHandler forwards every non-/local operator path 1:1 to the active
// session's operator with the player's bearer token injected from the
// keychain. SSE streams are flushed immediately (FlushInterval -1).
func (s *Server) proxyHandler() http.Handler {
	rp := &httputil.ReverseProxy{
		Rewrite:        s.rewrite,
		FlushInterval:  -1,
		ModifyResponse: s.onResponse,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			httpx.WriteError(w, apperr.New(http.StatusBadGateway, "operator-unreachable", "operator unreachable: "+err.Error()))
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, _, ok := s.sessions.target(); !ok {
			httpx.WriteError(w, apperr.New(http.StatusServiceUnavailable, "no-session", "not connected to a session; join one first"))
			return
		}
		rp.ServeHTTP(w, r)
	})
}

// rewrite points the request at the current operator and injects the token.
func (s *Server) rewrite(pr *httputil.ProxyRequest) {
	base, tok, ok := s.sessions.target()
	if !ok {
		return
	}
	u, err := url.Parse(base)
	if err != nil {
		return
	}
	pr.SetURL(u)
	pr.Out.Host = u.Host
	pr.Out.Header.Del("Authorization")
	pr.Out.Header.Del("Cookie")
	if tok != "" {
		pr.Out.Header.Set("Authorization", "Bearer "+tok)
	}
	// Browser EventSource bearer fallback is unnecessary behind the proxy.
	if q := pr.Out.URL.Query(); q.Has("token") {
		q.Del("token")
		pr.Out.URL.RawQuery = q.Encode()
	}
}

// onResponse keeps the keychain in step with token changes that flow through
// the proxy (refresh, host transfer) and refreshes after a 401.
func (s *Server) onResponse(resp *http.Response) error {
	path := resp.Request.URL.Path
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		s.sessions.wg.Go(func() { _, _ = s.sessions.RefreshToken(s.sessions.base) })
	case resp.StatusCode == http.StatusOK && resp.Request.Method == http.MethodPost &&
		(path == "/api/v1/auth/refresh" || path == "/api/v1/session/host"):
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(body))
		if err != nil {
			return nil
		}
		var tr api.TokenResponse
		if json.Unmarshal(body, &tr) != nil || tr.Token == "" {
			return nil
		}
		s.sessions.absorbProxyToken(path, tr)
	}
	return nil
}

// absorbProxyToken stores a token seen in a proxied response when it is ours:
// always for /auth/refresh, only when it names this player for host transfer.
func (s *Sessions) absorbProxyToken(path string, tr api.TokenResponse) {
	a, err := s.activeAttached()
	if err != nil {
		return
	}
	if path == "/api/v1/session/host" && (tr.Player == nil || tr.Player.Id != a.info.PlayerID) {
		return
	}
	s.storeToken(a, tr)
}
