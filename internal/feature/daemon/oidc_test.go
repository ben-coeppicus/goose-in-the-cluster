package daemon

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// fakeOIDCOp fakes the operator's OIDC endpoints (no real IdP).
type fakeOIDCOp struct {
	*httptest.Server
	mu        sync.Mutex
	loginRedi string
	cbRedi    string
}

func newFakeOIDCOp(t *testing.T, configured bool) *fakeOIDCOp {
	t.Helper()
	op := &fakeOIDCOp{}
	mux := http.NewServeMux()
	js := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			h(w, r)
		}
	}
	mux.HandleFunc("GET /api/v1/auth/config", js(func(w http.ResponseWriter, _ *http.Request) {
		if configured {
			fmt.Fprint(w, `{"identityMode":"oidc","oidc":{"issuer":"https://idp.example","clientId":"goose"}}`)
			return
		}
		fmt.Fprint(w, `{"identityMode":"local"}`)
	}))
	mux.HandleFunc("GET /api/v1/auth/oidc/login", js(func(w http.ResponseWriter, r *http.Request) {
		op.mu.Lock()
		op.loginRedi = r.URL.Query().Get("redirect_uri")
		op.mu.Unlock()
		fmt.Fprint(w, `{"authorizationUrl":"https://idp.example/auth?state=S1"}`)
	}))
	mux.HandleFunc("GET /api/v1/auth/oidc/callback", js(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		op.mu.Lock()
		op.cbRedi = q.Get("redirect_uri")
		op.mu.Unlock()
		if q.Get("code") != "C1" || q.Get("state") != "S1" {
			w.WriteHeader(401)
			fmt.Fprint(w, `{"code":"unauthorized","message":"invalid or expired OIDC state"}`)
			return
		}
		fmt.Fprintf(w, `{"token":"oidc-tok","principal":"player","expiresAt":"2099-01-01T00:00:00Z","player":{"id":%q,"displayName":"Ada Idp","isHost":false}}`, testPlayer)
	}))
	mux.HandleFunc("GET /api/v1/session", js(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"id":%q,"operatorVersion":"9.9.9"}`, testSession)
	}))
	// A quiet, held-open event stream: without it the daemon's live loop gets
	// a 404, ends the session and deletes the token while the test asserts it.
	mux.HandleFunc("GET /api/v1/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	op.Server = httptest.NewServer(mux)
	t.Cleanup(op.Close)
	return op
}

func newOIDCSessions(t *testing.T) (*Sessions, *localstore.Store, *keychain.Keychain) {
	t.Helper()
	st, kc := testutil.NewLocalStore(t), keychain.NewMemory()
	s := NewServer(Deps{Store: st, Keychain: kc, Version: "test", Credentials: fakeCreds{path: "/tmp/kube.yaml"}, MaintenanceInterval: -1})
	t.Cleanup(s.sessions.Stop)
	return s.sessions, st, kc
}

func TestOIDCLoginHappyPath(t *testing.T) {
	op := newFakeOIDCOp(t, true)
	s, st, kc := newOIDCSessions(t)
	l, err := s.StartOIDCLogin(context.Background(), op.URL)
	if err != nil {
		t.Fatal(err)
	}
	if l.AuthorizationURL != "https://idp.example/auth?state=S1" {
		t.Fatalf("auth url = %q", l.AuthorizationURL)
	}
	redirect := op.loginRedi
	if !strings.HasPrefix(redirect, "http://127.0.0.1:") || !strings.HasSuffix(redirect, oidcCallbackPath) {
		t.Fatalf("redirect_uri = %q", redirect)
	}
	// The provider redirects the browser to the daemon's loopback listener.
	go func() {
		resp, err := http.Get(redirect + "?" + url.Values{"code": {"C1"}, "state": {"S1"}}.Encode())
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := l.Wait(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if op.cbRedi != redirect {
		t.Fatalf("callback redirect_uri %q != login %q", op.cbRedi, redirect)
	}
	if res.Session.SessionID != testSession || res.Session.PlayerID != testPlayer || res.Session.KubeconfigPath != "/tmp/kube.yaml" {
		t.Fatalf("result: %+v", res.Session)
	}
	if tok, _ := kc.Get(tokenKey(testSession)); tok != "oidc-tok" {
		t.Fatalf("token = %q", tok)
	}
	if row, err := st.Q.GetLocalSession(ctx, testSession); err != nil || row.PlayerID != testPlayer || row.DisplayName != "Ada Idp" {
		t.Fatalf("row = %+v %v", row, err)
	}
	p, _ := s.loadProfile(ctx)
	if p.DisplayName == nil || *p.DisplayName != "Ada Idp" {
		t.Fatalf("profile name = %v", p.DisplayName)
	}
	if _, ok := s.Active(); !ok {
		t.Fatal("session should be attached")
	}
}

func TestOIDCLoginKeepsExistingProfileName(t *testing.T) {
	s, _, _ := newOIDCSessions(t)
	_, _ = s.mutateProfile(context.Background(), func(p *api.LocalProfile) { n := "Honk"; p.DisplayName = &n })
	s.adoptOIDCName(context.Background(), api.TokenResponse{Player: &api.Player{DisplayName: "Other"}})
	if p, _ := s.loadProfile(context.Background()); *p.DisplayName != "Honk" {
		t.Fatalf("name overwritten: %v", *p.DisplayName)
	}
}

func TestOIDCLoginNotConfigured(t *testing.T) {
	op := newFakeOIDCOp(t, false)
	s, _, _ := newOIDCSessions(t)
	_, err := s.StartOIDCLogin(context.Background(), op.URL)
	if err == nil || !strings.Contains(err.Error(), "local identity") {
		t.Fatalf("err = %v", err)
	}
}

func TestOIDCLoginBadStateAndTimeout(t *testing.T) {
	op := newFakeOIDCOp(t, true)
	s, _, kc := newOIDCSessions(t)
	l, err := s.StartOIDCLogin(context.Background(), op.URL)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		resp, err := http.Get(op.loginRedi + "?code=C1&state=evil")
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := l.Wait(ctx); err == nil || !strings.Contains(err.Error(), "OIDC state") {
		t.Fatalf("err = %v", err)
	}
	if _, err := kc.Get(tokenKey(testSession)); err == nil {
		t.Fatal("no token may be stored on failure")
	}
	l2, _ := s.StartOIDCLogin(context.Background(), op.URL)
	short, c2 := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer c2()
	if _, err := l2.Wait(short); err == nil || !strings.Contains(err.Error(), "not completed") {
		t.Fatalf("timeout err = %v", err)
	}
}
