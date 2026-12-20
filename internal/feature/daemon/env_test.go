package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
)

const (
	testSession = "01J9ZKQ8M3V4N5P6R7S8T9V0W1"
	testPlayer  = "01J9ZKQ8M3V4N5P6R7S8T9V0P1"
)

// fakeOp is an httptest operator: join, session, refresh, career, events and
// an echo endpoint reporting the Authorization header it received.
type fakeOp struct {
	*httptest.Server
	mu          sync.Mutex
	tokenSeq    int
	lastEventID []string
	events      chan string // raw SSE frames to emit
	careerPts   int
}

func newFakeOp(t *testing.T) *fakeOp {
	t.Helper()
	op := &fakeOp{events: make(chan string, 16), careerPts: 40}
	mux := http.NewServeMux()
	jsonMW := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			h(w, r)
		}
	}
	mux.HandleFunc("POST /api/v1/auth/join", jsonMW(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["code"] != "GOOSE-1" {
			w.WriteHeader(404)
			fmt.Fprint(w, `{"code":"not-found","message":"bad code"}`)
			return
		}
		op.writeToken(w)
	}))
	mux.HandleFunc("POST /api/v1/auth/refresh", jsonMW(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer tok-") {
			w.WriteHeader(401)
			fmt.Fprint(w, `{"code":"unauthorized","message":"bad token"}`)
			return
		}
		op.writeToken(w)
	}))
	mux.HandleFunc("GET /api/v1/session", jsonMW(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"id":%q,"operatorVersion":"9.9.9"}`, testSession)
	}))
	mux.HandleFunc("GET /api/v1/players/me/career", jsonMW(func(w http.ResponseWriter, _ *http.Request) {
		op.mu.Lock()
		pts := op.careerPts
		op.mu.Unlock()
		fmt.Fprintf(w, `{"playerId":%q,"exportedAt":"2026-01-01T00:00:00Z","career":{"points":%d,"rank":"gosling","reputation":1,"unlocks":["mod-a"]},`+
			`"badges":[{"badgeId":"first-blood","awardedAt":"2026-01-01T00:00:00Z"}],`+
			`"personalBests":[{"moduleSlug":"the-night-outage","score":88,"achievedAt":"2026-01-01T00:00:00Z"}]}`, testPlayer, pts)
	}))
	mux.HandleFunc("GET /api/v1/echo", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.Header.Get("Authorization"))
	})
	mux.HandleFunc("GET /api/v1/events", op.serveEvents)
	op.Server = httptest.NewServer(mux)
	t.Cleanup(op.Close)
	return op
}

func (o *fakeOp) writeToken(w http.ResponseWriter) {
	o.mu.Lock()
	o.tokenSeq++
	n := o.tokenSeq
	o.mu.Unlock()
	fmt.Fprintf(w, `{"token":"tok-%d","principal":"player","expiresAt":"2099-01-01T00:00:00Z","player":{"id":%q,"isHost":false}}`, n, testPlayer)
}

func (o *fakeOp) serveEvents(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	o.lastEventID = append(o.lastEventID, r.Header.Get("Last-Event-ID"))
	o.mu.Unlock()
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(200)
	fl := w.(http.Flusher)
	fl.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case f := <-o.events:
			fmt.Fprint(w, f)
			fl.Flush()
		}
	}
}

func (o *fakeOp) resumes() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.lastEventID...)
}

type fakeDisposer struct {
	mu    sync.Mutex
	calls []SessionInfo
}

func (d *fakeDisposer) DisposeCluster(_ context.Context, i SessionInfo) error {
	d.mu.Lock()
	d.calls = append(d.calls, i)
	d.mu.Unlock()
	return nil
}

func (d *fakeDisposer) count() int { d.mu.Lock(); defer d.mu.Unlock(); return len(d.calls) }

type fakeCreds struct{ path string }

func (f fakeCreds) FetchCredentials(context.Context, *opclient.Client, SessionInfo) (string, error) {
	return f.path, nil
}

type env struct {
	op   *fakeOp
	srv  *Server
	hs   *httptest.Server
	st   *localstore.Store
	kc   *keychain.Keychain
	disp *fakeDisposer
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{op: newFakeOp(t), st: testutil.NewLocalStore(t), kc: keychain.NewMemory(), disp: &fakeDisposer{}}
	e.srv = e.newServer(t)
	return e
}

// newServer builds a daemon over the env's store/keychain (also used to
// simulate a daemon restart).
func (e *env) newServer(t *testing.T) *Server {
	t.Helper()
	srv := NewServer(Deps{
		Store: e.st, Keychain: e.kc, Version: "test", Disposer: e.disp,
		Credentials: fakeCreds{path: "/tmp/kube.yaml"}, MaintenanceInterval: -1,
	})
	t.Cleanup(srv.sessions.Stop)
	e.hs = httptest.NewServer(srv.Router())
	t.Cleanup(e.hs.Close)
	return srv
}

func (e *env) join(t *testing.T) JoinResult {
	t.Helper()
	res, err := e.srv.Sessions().Join(context.Background(), JoinRequest{
		OperatorURL: e.op.URL, JoinCode: "GOOSE-1", DisplayName: "Honk", ProvisionJobID: "job-1"})
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	return res
}

func (e *env) get(t *testing.T, path string, out any) int {
	t.Helper()
	resp, err := http.Get(e.hs.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if out != nil {
		if s, ok := out.(*string); ok {
			*s = string(b)
		} else if err := json.Unmarshal(b, out); err != nil {
			t.Fatalf("decode %s: %v (%s)", path, err, b)
		}
	}
	return resp.StatusCode
}

// eventually polls cond until it holds or times out.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}
