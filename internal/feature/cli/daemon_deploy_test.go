package cli

import (
	"context"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func deployAdapters(t *testing.T, e *env, ctx context.Context) (*adapters, func()) {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(ctx)
	var a *adapters
	e.withLocal(func(l *local) {
		a = &adapters{d: &deps{local: l, op: e.op, prov: e.prov}, flags: cmd}
	})
	return a, func() {}
}

func deployReq() api.OperatorDeployRequest {
	return api.OperatorDeployRequest{Context: "kind-goose", MetricsConsent: api.OperatorDeployRequestMetricsConsentNo}
}

// A fresh host key lets the daemon read the join code back from the operator,
// and the deploy result's URL is reported; the key itself never leaks.
func TestDaemonDeployPopulatesJoinCodeAndOperatorURL(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	op := newFakeOperator(t, map[string]any{
		"POST /auth/host": api.TokenResponse{Token: "HOST-TOKEN", Principal: api.PrincipalHost},
		"GET /session":    api.Session{JoinCode: ptrStr("HONK-1234")},
	})
	e.op.tunnelURL = op.URL
	e.op.status = deploy.Status{URL: "http://goose-operator.goose-system:8080"}
	a, _ := deployAdapters(t, e, ctx)

	job, err := a.Deploy(ctx, deployReq())
	if err != nil {
		t.Fatal(err)
	}
	if job.State != api.JobStateSucceeded {
		t.Fatalf("state %s err %v", job.State, job.Error)
	}
	if job.JoinCode == nil || *job.JoinCode != "HONK-1234" {
		t.Fatalf("join code = %v", job.JoinCode)
	}
	if !op.saw("POST /auth/host") || !op.saw("GET /session") {
		t.Fatalf("operator calls: %v", op.requests)
	}
	if got := op.bodies["POST /auth/host"]; got == "" {
		t.Fatal("host login body missing")
	}
	if job.OperatorUrl == nil || *job.OperatorUrl != "http://goose-operator.goose-system:8080" {
		t.Fatalf("operator url = %v", job.OperatorUrl)
	}
}

// Without a fresh host key nothing can be read: the job still succeeds and
// carries only what is safely available.
func TestDaemonDeployWithoutHostKeyLeavesJoinCodeUnset(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.op.hostKey = ""
	a, _ := deployAdapters(t, e, ctx)
	job, err := a.Deploy(ctx, deployReq())
	if err != nil || job.State != api.JobStateSucceeded {
		t.Fatalf("%v %+v", err, job)
	}
	if job.JoinCode != nil {
		t.Fatalf("join code should be unset: %v", *job.JoinCode)
	}
}

// A failing readback must not fail the deploy.
func TestDaemonDeployReadbackFailureIsNotFatal(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	op := newFakeOperator(t, map[string]any{}) // every route 404s
	e.op.tunnelURL = op.URL
	a, _ := deployAdapters(t, e, ctx)
	job, err := a.Deploy(ctx, deployReq())
	if err != nil || job.State != api.JobStateSucceeded || job.JoinCode != nil {
		t.Fatalf("%v %+v", err, job)
	}
}
