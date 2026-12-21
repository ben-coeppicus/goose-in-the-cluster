//go:build e2e_cluster

// Package cluster is the real-cluster e2e: it runs the in-process operator
// over a real Kubernetes cluster (kind locally, Hetzner in the funded run),
// stages a launch module, performs the intended player fix with kubectl-like
// calls, and asserts the verifier marks the objectives from real cluster state.
//
//	GOOSE_E2E_CONTEXT=kind-goose-e2e go test -tags e2e_cluster ./test/e2e/cluster/...
package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil/opwire"
)

// connect returns a client for the cluster named by GOOSE_E2E_CONTEXT (default
// kind-goose-e2e). It refuses any context that is not explicitly chosen, so a
// stray kubeconfig default can never be played on.
func connect(t *testing.T) client.Client {
	t.Helper()
	kctx := os.Getenv("GOOSE_E2E_CONTEXT")
	if kctx == "" {
		kctx = "kind-goose-e2e"
	}
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, &clientcmd.ConfigOverrides{CurrentContext: kctx}).ClientConfig()
	if err != nil {
		t.Skipf("no kube context %q: %v", kctx, err)
	}
	c, err := client.New(cfg, client.Options{Scheme: opwire.Scheme()})
	if err != nil {
		t.Fatalf("kube client: %v", err)
	}
	return c
}

// game is one staged run on the real cluster.
type game struct {
	t      *testing.T
	o      *opwire.Operator
	k      client.Client
	host   string
	player string
	runID  string
	nss    []string
}

// start stages the module for a one-player flock. Namespaces the module uses
// are removed first and again at the end, so tests are repeatable.
func start(t *testing.T, slug string, namespaces ...string) *game {
	t.Helper()
	k := connect(t)
	g := &game{t: t, k: k, nss: namespaces}
	g.refuseForeignNamespaces()
	g.resetNamespaces()
	t.Cleanup(g.resetNamespaces)

	g.o = opwire.New(t, k)
	g.host = g.o.Token(t, "/api/v1/auth/host", map[string]string{"hostKey": "testhost"})
	if s, d := g.o.Do(t, "PUT", "/api/v1/metrics/consent", g.host, map[string]string{"choice": "no"}); s != 200 {
		t.Fatalf("consent -> %d: %s", s, d)
	}
	g.player = g.o.Token(t, "/api/v1/auth/join", map[string]string{"code": "TESTJOIN", "displayName": "Tester"})
	_, me := g.o.Do(t, "GET", "/api/v1/players/me", g.player, nil)
	var p struct{ Id string }
	_ = json.Unmarshal(me, &p)
	s, d := g.o.Do(t, "POST", "/api/v1/flocks", g.host, map[string]any{"name": "e2e", "playerIds": []string{p.Id}})
	if s != 201 {
		t.Fatalf("create flock -> %d: %s", s, d)
	}
	var f struct{ Id string }
	_ = json.Unmarshal(d, &f)
	s, d = g.o.Do(t, "POST", "/api/v1/runs", g.host, map[string]any{"moduleSlug": slug, "flockId": f.Id})
	if s != 201 {
		t.Fatalf("start run -> %d: %s", s, d)
	}
	var r struct{ Id string }
	_ = json.Unmarshal(d, &r)
	g.runID = r.Id
	return g
}

// playAreaLabel marks a namespace the operator created for a run. A namespace
// with a module's name but no label is somebody's real workload: the e2e must
// never delete it.
const playAreaLabel = "goose.dev/play-area"

func (g *game) isPlayArea(ns *corev1.Namespace) bool { return ns.Labels[playAreaLabel] == "true" }

// refuseForeignNamespaces aborts the test before anything is deleted when a
// module namespace already exists without the play-area label.
func (g *game) refuseForeignNamespaces() {
	g.t.Helper()
	for _, name := range g.nss {
		var ns corev1.Namespace
		err := g.k.Get(context.Background(), client.ObjectKey{Name: name}, &ns)
		if apierrors.IsNotFound(err) {
			continue
		}
		if err != nil {
			g.t.Fatalf("get namespace %s: %v", name, err)
		}
		if !g.isPlayArea(&ns) {
			g.t.Fatalf("namespace %q exists but is not labelled %s=true; refusing to delete it", name, playAreaLabel)
		}
	}
}

func (g *game) resetNamespaces() {
	ctx := context.Background()
	for _, name := range g.nss {
		var ns corev1.Namespace
		if err := g.k.Get(ctx, client.ObjectKey{Name: name}, &ns); err == nil && !g.isPlayArea(&ns) {
			g.t.Errorf("namespace %q lost its play-area label; leaving it alone", name)
			return
		}
	}
	for _, ns := range g.nss {
		_ = g.k.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})
	}
	for _, ns := range g.nss {
		deadline := time.Now().Add(2 * time.Minute)
		for time.Now().Before(deadline) {
			err := g.k.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{})
			if apierrors.IsNotFound(err) {
				break
			}
			time.Sleep(2 * time.Second)
		}
	}
}

// eventually polls fn every 2s until it returns "" (done) or the timeout hits,
// failing with the last reason.
func eventually(t *testing.T, timeout time.Duration, what string, fn func() string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	last := ""
	for time.Now().Before(deadline) {
		if last = fn(); last == "" {
			return
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("timed out after %s waiting for %s: %s", timeout, what, last)
}

// objectiveStates maps module objective id to its stored state.
func (g *game) objectiveStates() map[string]string {
	rows, err := g.o.Store.Q.ListObjectivesByRun(context.Background(), g.runID)
	if err != nil {
		g.t.Fatalf("list objectives: %v", err)
	}
	m := map[string]string{}
	for _, r := range rows {
		m[r.Ref] = r.State
	}
	return m
}

// verify runs the verifier until every listed objective is verified.
func (g *game) verify(timeout time.Duration, refs ...string) {
	g.t.Helper()
	eventually(g.t, timeout, "objectives "+strings.Join(refs, ",")+" verified", func() string {
		run := g.o.Run(g.t, g.runID)
		if _, err := g.o.Verify.VerifyRun(context.Background(), g.runID, g.o.Runs.Weights(context.Background(), run)); err != nil {
			return "verify error: " + err.Error()
		}
		states := g.objectiveStates()
		var open []string
		for _, r := range refs {
			if states[r] != "verified" {
				open = append(open, fmt.Sprintf("%s=%s", r, states[r]))
			}
		}
		return strings.Join(open, " ")
	})
}

// assertNotVerified fails if the objective is already verified (the module's
// problem must really exist before the player acts).
func (g *game) assertNotVerified(refs ...string) {
	g.t.Helper()
	run := g.o.Run(g.t, g.runID)
	_, _ = g.o.Verify.VerifyRun(context.Background(), g.runID, g.o.Runs.Weights(context.Background(), run))
	states := g.objectiveStates()
	for _, r := range refs {
		if states[r] == "verified" {
			g.t.Fatalf("objective %q is verified before any fix; states: %v", r, states)
		}
	}
}
