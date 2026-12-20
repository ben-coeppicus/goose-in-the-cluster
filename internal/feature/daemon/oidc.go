package daemon

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

const oidcCallbackPath = "/oidc/callback"

// OIDCLogin is an in-flight optional OIDC login (FR-83). The identity
// provider redirects the browser to a one-shot listener on 127.0.0.1; the
// daemon then redeems code+state at the operator and seats the player.
type OIDCLogin struct {
	// AuthorizationURL is the provider URL the player opens in a browser.
	AuthorizationURL string

	done chan oidcResult
	stop func()
}

type oidcResult struct {
	res JoinResult
	err error
}

// Wait blocks until the login completes, fails, or ctx ends, then releases
// the loopback listener.
func (l *OIDCLogin) Wait(ctx context.Context) (JoinResult, error) {
	defer l.stop()
	select {
	case r := <-l.done:
		return r.res, r.err
	case <-ctx.Done():
		return JoinResult{}, fmt.Errorf("OIDC login not completed: %w", ctx.Err())
	}
}

// Cancel abandons the login.
func (l *OIDCLogin) Cancel() { l.stop() }

// StartOIDCLogin begins the OIDC login on the operator at operatorURL (empty
// uses the Tunneler). It fails with a clear error when the operator is not
// OIDC-configured. The returned login must be Wait-ed on or Cancelled.
func (s *Sessions) StartOIDCLogin(ctx context.Context, operatorURL string) (*OIDCLogin, error) {
	if s.d.Store == nil || s.d.Keychain == nil {
		return nil, notConfigured("local store/keychain")
	}
	url, stopTunnel, err := s.resolveURL(ctx, operatorURL)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*OIDCLogin, error) {
		if stopTunnel != nil {
			stopTunnel()
		}
		return nil, err
	}
	anon, err := opclient.NewClient(url, nil)
	if err != nil {
		return fail(apperr.BadRequest(apperr.CodeInvalidRequest, "invalid operator URL: "+err.Error()))
	}
	cfg, err := anon.AuthConfig(ctx)
	if err != nil {
		return fail(wrapOpErr(err))
	}
	if cfg.IdentityMode != api.IdentityModeOidc || cfg.Oidc == nil {
		return fail(apperr.New(http.StatusNotFound, apperr.CodeNotConfigured,
			"this operator uses local identity; join with a session code instead of OIDC login"))
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fail(fmt.Errorf("listen for OIDC callback: %w", err))
	}
	redirect := "http://" + ln.Addr().String() + oidcCallbackPath
	authURL, err := anon.OIDCLoginURL(ctx, redirect)
	if err != nil {
		_ = ln.Close()
		return fail(wrapOpErr(err))
	}

	l := &OIDCLogin{AuthorizationURL: authURL, done: make(chan oidcResult, 1)}
	srv := &http.Server{ReadHeaderTimeout: 10 * time.Second}
	var once sync.Once
	var handedOff atomic.Bool // the attached session owns the tunnel after success
	l.stop = func() {
		once.Do(func() {
			shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = srv.Shutdown(shutCtx)
			if stopTunnel != nil && !handedOff.Load() {
				stopTunnel()
			}
		})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+oidcCallbackPath, func(w http.ResponseWriter, r *http.Request) {
		res, err := s.finishOIDC(r.Context(), anon, url, r, redirect, stopTunnel, &handedOff)
		writeOIDCPage(w, err)
		select {
		case l.done <- oidcResult{res, err}:
		default:
		}
	})
	srv.Handler = mux
	go func() { _ = srv.Serve(ln) }()
	return l, nil
}

// finishOIDC redeems the provider's code at the operator and seats the
// player: token to the keychain, local session row, profile name, credentials.
func (s *Sessions) finishOIDC(ctx context.Context, anon *opclient.Client, url string, r *http.Request, redirect string,
	stopTunnel func(), handedOff *atomic.Bool) (JoinResult, error) {
	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		return JoinResult{}, fmt.Errorf("identity provider refused the login: %s", e)
	}
	code, state := q.Get("code"), q.Get("state")
	if code == "" || state == "" {
		return JoinResult{}, errors.New("OIDC callback is missing code or state")
	}
	tr, err := anon.OIDCCallback(ctx, code, state, redirect)
	if err != nil {
		return JoinResult{}, wrapOpErr(err)
	}
	name := s.profileDisplayName(ctx)
	if tr.Player != nil && tr.Player.DisplayName != "" {
		name = tr.Player.DisplayName
	}
	out, err := s.completeJoin(ctx, url, tr, name, "")
	if err != nil {
		return JoinResult{}, err
	}
	s.adoptOIDCName(ctx, tr)
	handedOff.Store(true)
	s.attachJoined(out, url, stopTunnel)
	return JoinResult{
		Session: out.info, Principal: out.principal, ExpiresAt: out.expires, CredentialsError: out.credErr,
	}, nil
}

// adoptOIDCName gives a still-unnamed local profile the identity provider's
// display name. Only the operator-assigned player id (never the raw subject,
// email or tokens) is kept, in local_sessions.player_id.
func (s *Sessions) adoptOIDCName(ctx context.Context, tr api.TokenResponse) {
	if tr.Player == nil || tr.Player.DisplayName == "" {
		return
	}
	_, _ = s.mutateProfile(ctx, func(p *api.LocalProfile) {
		if p.DisplayName == nil || *p.DisplayName == "" {
			n := tr.Player.DisplayName
			p.DisplayName = &n
		}
	})
}

func writeOIDCPage(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = fmt.Fprintf(w, "<h1>Login failed</h1><p>%s</p>", html.EscapeString(err.Error()))
		return
	}
	_, _ = fmt.Fprint(w, "<h1>Signed in</h1><p>You can close this tab and return to goose.</p>")
}
