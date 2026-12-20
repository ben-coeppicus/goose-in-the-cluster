// Package integration tests the full operator HTTP surface against a fake
// cluster and an in-memory SQLite store — the real game loop end to end.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/runs"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/verifier"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil/opwire"
)

type operator struct {
	w       *opwire.Operator
	server  *httptest.Server
	store   *store.Store
	k8s     client.Client
	bus     *events.Bus
	runs    *runs.Service
	verify  *verifier.Engine
	content *content.Service
}

func newOperator(t *testing.T) *operator {
	t.Helper()
	k8s := fake.NewClientBuilder().WithScheme(opwire.Scheme()).Build()
	w := opwire.New(t, k8s)
	return &operator{w: w, server: w.Server, store: w.Store, k8s: k8s, bus: w.Bus, runs: w.Runs, verify: w.Verify, content: w.Content}
}

func (o *operator) do(t *testing.T, method, path, token string, body any) (int, []byte) {
	t.Helper()
	return o.w.Do(t, method, path, token, body)
}

func (o *operator) token(t *testing.T, path string, body any) string {
	t.Helper()
	return o.w.Token(t, path, body)
}

// TestColdOpenEndToEnd plays the first-day module through the HTTP API: host
// auth, consent, join, start run, fix the cluster, verify, score, debrief.
func TestColdOpenEndToEnd(t *testing.T) {
	o := newOperator(t)
	ctx := context.Background()

	hostToken := o.token(t, "/api/v1/auth/host", map[string]string{"hostKey": "testhost"})

	// Consent is forced before play (FR-52).
	if status, data := o.do(t, "PUT", "/api/v1/metrics/consent", hostToken, map[string]string{"choice": "yes"}); status != 200 {
		t.Fatalf("consent -> %d: %s", status, data)
	}

	playerToken := o.token(t, "/api/v1/auth/join", map[string]string{"code": "TESTJOIN", "displayName": "Tester"})
	// Resolve the seated player's id.
	_, meData := o.do(t, "GET", "/api/v1/players/me", playerToken, nil)
	var me struct {
		Id string `json:"id"`
	}
	_ = json.Unmarshal(meData, &me)

	// The host seats the player in a flock and starts the run for it.
	status, flockData := o.do(t, "POST", "/api/v1/flocks", hostToken, map[string]any{
		"name": "Test flock", "playerIds": []string{me.Id},
	})
	if status != 201 {
		t.Fatalf("create flock -> %d: %s", status, flockData)
	}
	var flock struct {
		Id string `json:"id"`
	}
	_ = json.Unmarshal(flockData, &flock)

	// Start the cold-open run (host).
	status, data := o.do(t, "POST", "/api/v1/runs", hostToken, map[string]any{
		"moduleSlug": "first-day-on-the-job", "flockId": flock.Id,
	})
	if status != 201 {
		t.Fatalf("start run -> %d: %s", status, data)
	}
	var run struct {
		Id         string `json:"id"`
		Phase      string `json:"phase"`
		Objectives []struct {
			Id    string `json:"id"`
			State string `json:"state"`
		} `json:"objectives"`
	}
	_ = json.Unmarshal(data, &run)
	if run.Id == "" || len(run.Objectives) != 3 {
		t.Fatalf("run missing objectives: %s", data)
	}

	// The module staged the onboarding namespace into the play area.
	var ns corev1.Namespace
	if err := o.k8s.Get(ctx, client.ObjectKey{Name: "onboarding"}, &ns); err != nil {
		t.Fatalf("staging did not create onboarding namespace: %v", err)
	}

	// The player fixes the cluster: make the staged deployment healthy and add
	// a running pod. Monitoring reads real cluster state (FR-16).
	var dep appsv1.Deployment
	if err := o.k8s.Get(ctx, client.ObjectKey{Namespace: "onboarding", Name: "hello-goose"}, &dep); err != nil {
		t.Fatalf("get staged deployment: %v", err)
	}
	dep.Status.ReadyReplicas = 1
	dep.Status.Replicas = 1
	if err := o.k8s.Status().Update(ctx, &dep); err != nil {
		t.Fatalf("update deployment status: %v", err)
	}
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "hello-goose", Namespace: "onboarding"},
		Status: corev1.PodStatus{
			Phase:      corev1.PodRunning,
			Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}},
		},
	}
	if err := o.k8s.Create(ctx, pod); err != nil {
		t.Fatalf("create pod: %v", err)
	}

	// Monitoring verifies the objectives (FR-16/31).
	res, err := o.verify.VerifyRun(ctx, run.Id, o.runs.Weights(ctx, mustRun(t, o, run.Id)))
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !res.AllVerified {
		t.Fatalf("expected all objectives verified, got %+v", res)
	}

	// Scoreboard reflects correctness.
	status, data = o.do(t, "GET", "/api/v1/runs/"+run.Id+"/scores", playerToken, nil)
	if status != 200 {
		t.Fatalf("scores -> %d: %s", status, data)
	}
	var sb struct {
		Flock struct {
			Total float64 `json:"total"`
		} `json:"flock"`
	}
	_ = json.Unmarshal(data, &sb)
	if sb.Flock.Total <= 0 {
		t.Fatalf("expected positive flock score, got %s", data)
	}

	// Debrief is available and renders markdown.
	status, data = o.do(t, "GET", "/api/v1/runs/"+run.Id+"/debrief?format=md", playerToken, nil)
	if status != 200 || !bytes.Contains(data, []byte("Debrief")) {
		t.Fatalf("debrief -> %d: %s", status, data)
	}

	// The stage dashboard aggregates the game for the TV.
	status, data = o.do(t, "GET", "/api/v1/stage/dashboard", "", nil)
	if status != 200 {
		t.Fatalf("stage dashboard -> %d: %s", status, data)
	}
}

func mustRun(t *testing.T, o *operator, runID string) storegen.Run {
	t.Helper()
	row, err := o.store.Q.GetRun(context.Background(), runID)
	if err != nil {
		t.Fatalf("get run: %v", err)
	}
	return row
}

// TestLocalSurfaceRefused checks the operator never serves /local.
func TestLocalSurfaceRefused(t *testing.T) {
	o := newOperator(t)
	status, _ := o.do(t, "GET", "/api/v1/local/state", "", nil)
	if status != 404 {
		t.Fatalf("expected /local refused with 404, got %d", status)
	}
}

// TestHealthAndVersion checks the public meta endpoints.
func TestHealthAndVersion(t *testing.T) {
	o := newOperator(t)
	if status, _ := o.do(t, "GET", "/api/v1/healthz", "", nil); status != 200 {
		t.Fatalf("healthz -> %d", status)
	}
	status, data := o.do(t, "GET", "/api/v1/version", "", nil)
	if status != 200 || !bytes.Contains(data, []byte("apiVersion")) {
		t.Fatalf("version -> %d: %s", status, data)
	}
}
