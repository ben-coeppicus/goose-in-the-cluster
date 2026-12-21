// Package opwire assembles a complete in-process operator (every feature
// service plus the HTTP API) over a given Kubernetes client and an in-memory
// store. The integration tests run it over a fake cluster; the cluster e2e
// runs the same wiring over a real one.
package opwire

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	apiserver "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/auth"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/campaigns"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/dashboards"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/extensions"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/flocks"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/learning"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/metrics"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/objectives"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/players"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/runs"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/session"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/staging"
	storyfeature "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	scenariostory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/verifier"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	pkgmetrics "github.com/ben-coeppicus/goose-in-the-cluster/pkg/metrics"
)

// Operator is the assembled in-process operator.
type Operator struct {
	Server  *httptest.Server
	Store   *store.Store
	K8s     client.Client
	Bus     *events.Bus
	Runs    *runs.Service
	Verify  *verifier.Engine
	Chaos   *chaos.Engine
	Content *content.Service
}

// Scheme returns a scheme with every type the game touches.
func Scheme() *runtime.Scheme {
	s := runtime.NewScheme()
	_ = corev1.AddToScheme(s)
	_ = appsv1.AddToScheme(s)
	_ = batchv1.AddToScheme(s)
	_ = rbacv1.AddToScheme(s)
	_ = networkingv1.AddToScheme(s)
	return s
}

// New wires the operator over k8s with join code TESTJOIN and host key "testhost".
func New(t *testing.T, k8s client.Client) *Operator {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "TESTJOIN", "testhost")
	bus := testutil.NewBus(st)

	contentSvc := content.New(st)
	authSvc := auth.New(st, bus, config.OIDCConfig{}, "")
	sessionSvc := session.New(st, bus, authSvc)
	playersSvc := players.New(st, bus, contentSvc)
	flocksSvc := flocks.New(st, bus)
	clusterSvc := cluster.New(k8s, st, bus)
	stagingSvc := staging.New(k8s, st, bus, contentSvc)
	scoringSvc := scoring.New(st, bus)
	chaosEng := chaos.New(k8s, st, bus, contentSvc.InternalChaosPack)
	director := scenariostory.New(st, bus)
	verifyEng := verifier.New(k8s, st, bus, scoringSvc)
	runsSvc := runs.New(st, bus, contentSvc, scoringSvc, stagingSvc, sessionSvc, clusterSvc, chaosEng, director)
	metricsSvc := metrics.New(st, bus, pkgmetrics.Noop{}, "")
	extensionsSvc := extensions.New(contentSvc)
	gatheringSvc := gathering.New(st, bus)
	dashboardsSvc := dashboards.New(st, sessionSvc, flocksSvc, clusterSvc, scoringSvc)
	campaignsSvc := campaigns.New(st, bus, contentSvc, runsSvc)
	learningSvc := learning.New(st, bus, contentSvc)
	storySvc := storyfeature.New(st, bus, director).WithContent(contentSvc)
	objectivesSvc := objectives.New(st)

	if err := contentSvc.LoadOfficial(context.Background(), contentfs.Official); err != nil {
		t.Fatalf("load content: %v", err)
	}

	srv := apiserver.NewServer(apiserver.Deps{
		Store: st, Bus: bus, Auth: authSvc, Session: sessionSvc, Players: playersSvc,
		Flocks: flocksSvc, Content: contentSvc, Cluster: clusterSvc, Staging: stagingSvc,
		Runs: runsSvc, Scoring: scoringSvc, Metrics: metricsSvc, Extensions: extensionsSvc,
		Gathering: gatheringSvc, Dashboards: dashboardsSvc, Story: storySvc, Objectives: objectivesSvc,
		Campaigns: campaignsSvc, Learning: learningSvc, OperatorURL: "http://localhost",
	})
	hs := httptest.NewServer(srv.Router())
	t.Cleanup(hs.Close)
	return &Operator{Server: hs, Store: st, K8s: k8s, Bus: bus, Runs: runsSvc, Verify: verifyEng, Chaos: chaosEng, Content: contentSvc}
}

// Do issues an API request and returns status and body.
func (o *Operator) Do(t *testing.T, method, path, token string, body any) (int, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, o.Server.URL+path, rdr)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data
}

// Token posts to an auth endpoint and returns the bearer token.
func (o *Operator) Token(t *testing.T, path string, body any) string {
	t.Helper()
	status, data := o.Do(t, "POST", path, "", body)
	if status != 200 {
		t.Fatalf("%s -> %d: %s", path, status, data)
	}
	var tr struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(data, &tr)
	if tr.Token == "" {
		t.Fatalf("no token in %s", data)
	}
	return tr.Token
}

// Run fetches the stored run row.
func (o *Operator) Run(t *testing.T, id string) storegen.Run {
	t.Helper()
	row, err := o.Store.Q.GetRun(context.Background(), id)
	if err != nil {
		t.Fatalf("get run: %v", err)
	}
	return row
}
