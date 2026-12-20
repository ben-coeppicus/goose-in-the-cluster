package cli

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func oidcRoutes(configured bool) map[string]any {
	cfg := api.AuthConfig{IdentityMode: api.IdentityModeLocal}
	if configured {
		cfg = api.AuthConfig{IdentityMode: api.IdentityModeOidc, Oidc: &api.OidcConfig{Issuer: "https://idp.example", ClientId: "goose"}}
	}
	return map[string]any{
		"GET /auth/config":        cfg,
		"GET /auth/oidc/login":    api.OidcLoginRedirect{AuthorizationUrl: "https://idp.example/auth?state=S1"},
		"GET /auth/oidc/callback": api.TokenResponse{Token: "oidc-tok", Principal: api.PrincipalPlayer, Player: &api.Player{Id: "PLAYER1", DisplayName: "Ada"}},
		"GET /session":            api.Session{Id: "SESSION1", OperatorVersion: "dev"},
	}
}

// stubOpener replaces the browser opener; the "browser" hits the daemon's
// loopback redirect, learned from the operator fake's login request.
func stubOpener(t *testing.T, op *fakeOperator, openErr error) *[]string {
	t.Helper()
	var mu sync.Mutex
	var opened []string
	old := openURL
	openURL = func(u string) error {
		mu.Lock()
		opened = append(opened, u)
		mu.Unlock()
		if openErr != nil {
			return openErr
		}
		go func() { followLoopback(op) }()
		return nil
	}
	t.Cleanup(func() { openURL = old })
	return &opened
}

func followLoopback(op *fakeOperator) {
	op.mu.Lock()
	redirect := op.lastRedirect
	op.mu.Unlock()
	if redirect == "" {
		return
	}
	if resp, err := http.Get(redirect + "?code=C1&state=S1"); err == nil {
		_ = resp.Body.Close()
	}
}

func TestSessionLoginOpensBrowserAndStoresToken(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, oidcRoutes(true))
	opened := stubOpener(t, op, nil)
	out, err := e.run("", "session", "login", "--operator-url", op.URL, "--timeout", "10s")
	if err != nil {
		t.Fatalf("login: %v\n%s", err, out)
	}
	if len(*opened) != 1 || !strings.Contains((*opened)[0], "idp.example") {
		t.Fatalf("opened = %v", *opened)
	}
	if tok, _ := e.kc.Get(sessionTokenKey("SESSION1")); tok != "oidc-tok" {
		t.Fatalf("token = %q", tok)
	}
	if !strings.Contains(out, "Signed in") || len(e.ctl.ensured) != 1 {
		t.Fatalf("out=%s ensured=%v", out, e.ctl.ensured)
	}
	e.withLocal(func(l *local) {
		row, err := l.st.Q.GetLocalSession(context.Background(), "SESSION1")
		if err != nil || row.PlayerID != "PLAYER1" || row.OperatorUrl != op.URL {
			t.Fatalf("row = %+v %v", row, err)
		}
	})
}

func TestSessionLoginBrowserFailurePrintsURL(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, oidcRoutes(true))
	stubOpener(t, op, context.Canceled)
	out, err := e.run("", "session", "login", "--operator-url", op.URL, "--timeout", "300ms")
	if err == nil || !strings.Contains(err.Error(), "OIDC login") {
		t.Fatalf("want timeout error, got %v", err)
	}
	if !strings.Contains(out, "https://idp.example/auth?state=S1") {
		t.Fatalf("URL not printed:\n%s", out)
	}
}

func TestSessionLoginNoBrowserFlag(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, oidcRoutes(true))
	opened := stubOpener(t, op, nil)
	out, err := e.run("", "session", "login", "--operator-url", op.URL, "--no-browser", "--timeout", "300ms")
	if err == nil || len(*opened) != 0 || !strings.Contains(out, "idp.example") {
		t.Fatalf("err=%v opened=%v out=%s", err, *opened, out)
	}
}

func TestSessionLoginNotConfigured(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, oidcRoutes(false))
	_, err := e.run("", "session", "login", "--operator-url", op.URL)
	if err == nil || !strings.Contains(err.Error(), "local identity") {
		t.Fatalf("err = %v", err)
	}
}
