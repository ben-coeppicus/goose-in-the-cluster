package daemon

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type fakeDeployer struct{ undeployed bool }

func (f *fakeDeployer) Status(context.Context) (api.OperatorStatus, error) {
	return api.OperatorStatus{Deployed: true}, nil
}
func (f *fakeDeployer) Deploy(_ context.Context, r api.OperatorDeployRequest) (api.OperatorDeployJob, error) {
	return api.OperatorDeployJob{Id: "job", State: "running"}, nil
}
func (f *fakeDeployer) Undeploy(context.Context) error { f.undeployed = true; return nil }

type fakeReady struct{ n int }

func (f *fakeReady) Check(context.Context) (api.ReadinessReport, error) {
	f.n++
	return api.ReadinessReport{Ready: true, Checks: []api.ReadinessCheck{}}, nil
}

func TestOperatorAndReadinessDelegation(t *testing.T) {
	e := newEnv(t)
	// Unwired deps answer 503 not-configured.
	if code := e.get(t, "/api/v1/local/operator", nil); code != http.StatusServiceUnavailable {
		t.Fatalf("unwired operator: %d", code)
	}
	dep, rdy := &fakeDeployer{}, &fakeReady{}
	e.srv.d.Deployer, e.srv.d.Readiness = dep, rdy

	var st api.OperatorStatus
	if code := e.get(t, "/api/v1/local/operator", &st); code != 200 || !st.Deployed {
		t.Fatalf("operator %d %+v", code, st)
	}
	var job api.OperatorDeployJob
	if code := e.send(t, "POST", "/api/v1/local/operator/deploy",
		map[string]any{"context": "kind", "metricsConsent": "off"}, &job); code != 202 || job.Id != "job" {
		t.Fatalf("deploy %d %+v", code, job)
	}
	if code := e.send(t, "DELETE", "/api/v1/local/operator", nil, nil); code != 202 || !dep.undeployed {
		t.Fatalf("undeploy %d", code)
	}
	var rep api.ReadinessReport
	e.get(t, "/api/v1/local/readiness", &rep) // GET runs once, then serves the cache
	e.get(t, "/api/v1/local/readiness", &rep)
	if !rep.Ready || rdy.n != 1 {
		t.Fatalf("readiness cache: ready=%v runs=%d", rep.Ready, rdy.n)
	}
	e.send(t, "POST", "/api/v1/local/readiness", nil, &rep)
	if rdy.n != 2 {
		t.Fatalf("POST should re-run, runs=%d", rdy.n)
	}
}

func TestValidateLocalContent(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	var rep api.ValidationReport
	if code := e.send(t, "POST", "/api/v1/local/content/validate", map[string]any{"path": dir}, &rep); code != 200 || rep.Found.Modules == nil {
		t.Fatalf("validate %d %+v", code, rep)
	}
	if code := e.send(t, "POST", "/api/v1/local/content/validate", map[string]any{"path": filepath.Join(dir, "missing")}, nil); code != 400 {
		t.Fatalf("missing path: %d", code)
	}
	_ = os.Remove(dir)
}
