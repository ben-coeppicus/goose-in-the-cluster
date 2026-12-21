package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// fakeProv is an in-memory provisioner.
type fakeProv struct {
	mu        sync.Mutex
	previews  int
	provision int
	destroyed []string
	job       api.ProvisionJob
}

func (f *fakeProv) Preview(context.Context, api.ProvisionPreviewRequest) (api.ProvisionPreview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.previews++
	tok := "tok"
	return api.ProvisionPreview{Provider: "hetzner", EstimatedMonthlyCost: "€10", ConfirmationToken: &tok}, nil
}

func (f *fakeProv) Provision(context.Context, api.ProvisionRequest) (api.ProvisionJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.provision++
	return f.job, nil
}

func (f *fakeProv) GetJob(_ context.Context, id string) (api.ProvisionJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	j := f.job
	j.Id = id
	if len(f.destroyed) > 0 {
		j.State = api.JobStateDestroyed
	}
	return j, nil
}

func (f *fakeProv) Destroy(_ context.Context, id string) (api.ProvisionJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.destroyed = append(f.destroyed, id)
	return f.job, nil
}

// fakeOp records operator deploy calls.
type fakeOp struct {
	mu        sync.Mutex
	deploys   []deploy.Options
	targets   []deploy.Target
	undeploys []deploy.UndeployOptions
	hostKey   string
	tunnelURL string
	status    deploy.Status
}

func (f *fakeOp) Deploy(_ context.Context, t deploy.Target, o deploy.Options) (*deploy.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deploys, f.targets = append(f.deploys, o), append(f.targets, t)
	res := &deploy.Result{
		Preview: deploy.Preview{
			Objects:  []kube.Object{{Kind: "Namespace", Name: "goose-system", Action: kube.ActionCreate}},
			Boundary: "play-area namespaces only", Reset: "namespaces are deleted",
		},
		Status: deploy.Status{Deployed: true, Healthy: true, Version: "dev", ReadyReplicas: 1, Replicas: 1, URL: f.status.URL},
	}
	if !o.DryRun {
		res.Applied, res.HostKey = true, f.hostKey
	}
	return res, nil
}

func (f *fakeOp) Inspect(context.Context, deploy.Target) (deploy.Status, error) { return f.status, nil }

func (f *fakeOp) Undeploy(_ context.Context, _ deploy.Target, o deploy.UndeployOptions) ([]kube.Object, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.undeploys = append(f.undeploys, o)
	return []kube.Object{{Kind: "Namespace", Name: "goose-system"}}, nil
}

func (f *fakeOp) Tunnel(context.Context, deploy.Target) (string, func(), error) {
	return f.tunnelURL, func() {}, nil
}

// fakeDaemonCtl records daemon lifecycle calls.
type fakeDaemonCtl struct {
	ensured []bool // restart flags
	stops   int
}

func (f *fakeDaemonCtl) ensure(_ context.Context, _, _ string, restart bool) error {
	f.ensured = append(f.ensured, restart)
	return nil
}

func (f *fakeDaemonCtl) stop(context.Context, string) (bool, error) { f.stops++; return true, nil }

// env is one test's isolated goose installation.
type env struct {
	t    *testing.T
	prov *fakeProv
	op   *fakeOp
	ctl  *fakeDaemonCtl
	kc   *keychain.Keychain
	dir  string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("GOOSE_KEYCHAIN", "file")
	// Tests run as a dev build; most pretend to be a release so the operator image exists.
	oldDev := isDevBuild
	isDevBuild = func() bool { return false }
	t.Cleanup(func() { isDevBuild = oldDev })
	// Unused port: the daemon is "down" unless a test starts a fake one.
	t.Setenv("GOOSE_DAEMON_ADDR", "127.0.0.1:1")
	e := &env{
		t: t, dir: dir, kc: keychain.NewMemory(), ctl: &fakeDaemonCtl{},
		prov: &fakeProv{job: api.ProvisionJob{State: api.JobStateSucceeded, KubeconfigPath: ptrStr("/tmp/kc.yaml")}},
		op:   &fakeOp{hostKey: "HOST-KEY-123"},
	}
	oldDeps, oldCtl, oldPoll := newDeps, daemonCtl, jobPollInterval
	newDeps = func(cmd *cobra.Command) (*deps, error) {
		st, err := localstore.Open(cmd.Context(), filepath.Join(dir, "goose", "goose.db"))
		if err != nil {
			return nil, err
		}
		return &deps{local: &local{dataDir: filepath.Join(dir, "goose"), st: st, kc: e.kc}, prov: e.prov, op: e.op}, nil
	}
	daemonCtl, jobPollInterval = e.ctl, 0
	t.Cleanup(func() { newDeps, daemonCtl, jobPollInterval = oldDeps, oldCtl, oldPoll })
	return e
}

func ptrStr(s string) *string { return &s }

// run executes the goose CLI with the given stdin and returns combined output.
func (e *env) run(stdinText string, args ...string) (string, error) {
	e.t.Helper()
	root := NewRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(stdinText))
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// withLocal runs fn against the test's local store.
func (e *env) withLocal(fn func(l *local)) {
	e.t.Helper()
	st, err := localstore.Open(context.Background(), filepath.Join(e.dir, "goose", "goose.db"))
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	fn(&local{dataDir: filepath.Join(e.dir, "goose"), st: st, kc: e.kc})
}

// fakeOperator serves the operator API subset the CLI calls.
type fakeOperator struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
	// lastRedirect is the redirect_uri of the latest OIDC login request.
	lastRedirect string
	bodies       map[string]string
}

func newFakeOperator(t *testing.T, routes map[string]any) *fakeOperator {
	t.Helper()
	f := &fakeOperator{bodies: map[string]string{}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/v1")
		body := new(bytes.Buffer)
		_, _ = body.ReadFrom(r.Body)
		f.mu.Lock()
		f.requests = append(f.requests, key)
		f.bodies[key] = body.String()
		if ru := r.URL.Query().Get("redirect_uri"); ru != "" && strings.HasSuffix(r.URL.Path, "/oidc/login") {
			f.lastRedirect = ru
		}
		f.mu.Unlock()
		resp, ok := routes[key]
		if !ok && key == "GET /events" {
			// A quiet held-open stream: a 404 here makes an in-process daemon
			// end the session and delete its token mid-assertion.
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			return
		}
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"not-found","message":"no such route in fake"}`))
			return
		}
		status := http.StatusOK
		if s, ok := resp.(reply); ok {
			status, resp = s.code, s.body
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if resp != nil {
			_ = json.NewEncoder(w).Encode(resp)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

type reply struct {
	code int
	body any
}

func (f *fakeOperator) saw(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.requests {
		if r == key {
			return true
		}
	}
	return false
}

// fakeDaemonAddr starts a fake daemon /local API and points the CLI at it.
func fakeDaemonAddr(t *testing.T, routes map[string]any) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"status":"ok"}`)) })
	for path, body := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(body)
		})
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	t.Setenv("GOOSE_DAEMON_ADDR", ln.Addr().String())
}
