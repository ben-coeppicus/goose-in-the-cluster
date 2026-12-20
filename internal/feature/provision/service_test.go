package provision

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/provision"
	_ "github.com/ben-coeppicus/goose-in-the-cluster/internal/provision/hetzner" // register provider
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type fakeRunner struct {
	preview    provision.Preview
	upResult   provision.Result
	upErr      error
	destroyErr error
	gotSpec    provision.Spec
	gotCreds   provision.Credentials
}

func (f *fakeRunner) Preview(_ context.Context, _ provision.Spec, _ provision.Credentials) (provision.Preview, error) {
	return f.preview, nil
}

func (f *fakeRunner) Up(_ context.Context, spec provision.Spec, creds provision.Credentials, progress chan<- provision.Progress) (provision.Result, error) {
	f.gotSpec, f.gotCreds = spec, creds
	progress <- provision.Progress{Stage: "vms", Percent: 45, Message: "creating servers"}
	return f.upResult, f.upErr
}

func (f *fakeRunner) Destroy(_ context.Context, spec provision.Spec, _ provision.Credentials, _ chan<- provision.Progress) error {
	f.gotSpec = spec
	return f.destroyErr
}

func newService(t *testing.T, run *fakeRunner) (*Service, *keychain.Keychain) {
	t.Helper()
	st := testutil.NewLocalStore(t)
	kc := keychain.NewMemory()
	return New(st, kc, run), kc
}

func previewToken(t *testing.T, s *Service) string {
	t.Helper()
	pv, err := s.Preview(context.Background(), api.ProvisionPreviewRequest{Provider: api.ProvisionPreviewRequestProviderHetzner})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if pv.ConfirmationToken == nil || *pv.ConfirmationToken == "" {
		t.Fatalf("no confirmation token")
	}
	return *pv.ConfirmationToken
}

func waitForState(t *testing.T, s *Service, jobID string, want api.JobState) api.ProvisionJob {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		j, err := s.GetJob(context.Background(), jobID)
		if err != nil {
			t.Fatalf("get job: %v", err)
		}
		if j.State == want {
			return j
		}
		if j.State == api.JobStateFailed && want != api.JobStateFailed {
			t.Fatalf("job failed: %v", j.Error)
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("job %s did not reach %s", jobID, want)
	return api.ProvisionJob{}
}

func TestPreviewIssuesTokenAndCost(t *testing.T) {
	run := &fakeRunner{preview: provision.Preview{
		Changes:       []provision.Change{{Action: "create", Resource: "urn:server", Detail: "hcloud"}},
		EstimatedCost: "≈ €16.47/month",
	}}
	s, kc := newService(t, run)
	_ = kc.Set(TokenKey("hetzner"), "tok")
	pv, err := s.Preview(context.Background(), api.ProvisionPreviewRequest{Provider: api.ProvisionPreviewRequestProviderHetzner})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(pv.Changes) != 1 || pv.EstimatedMonthlyCost == "" || pv.ConfirmationToken == nil {
		t.Fatalf("preview = %+v", pv)
	}
}

func TestPreviewRequiresProviderToken(t *testing.T) {
	s, _ := newService(t, &fakeRunner{})
	_, err := s.Preview(context.Background(), api.ProvisionPreviewRequest{Provider: api.ProvisionPreviewRequestProviderHetzner})
	if err == nil {
		t.Fatalf("expected provider-token-missing error")
	}
}

func TestProvisionRequiresConfirmationToken(t *testing.T) {
	s, kc := newService(t, &fakeRunner{})
	_ = kc.Set(TokenKey("hetzner"), "tok")
	_, err := s.Provision(context.Background(), api.ProvisionRequest{
		Provider: api.ProvisionRequestProviderHetzner, ConfirmationToken: "bogus",
	})
	if err == nil {
		t.Fatalf("expected invalid-token error")
	}
}

func TestProvisionRequiresProviderToken(t *testing.T) {
	s, kc := newService(t, &fakeRunner{})
	_ = kc.Set(TokenKey("hetzner"), "tok")
	token := previewToken(t, s)
	// Remove the token after preview so Provision hits the missing-token path.
	_ = kc.Delete(TokenKey("hetzner"))
	_, err := s.Provision(context.Background(), api.ProvisionRequest{
		Provider: api.ProvisionRequestProviderHetzner, ConfirmationToken: token,
	})
	if err == nil {
		t.Fatalf("expected provider-token-missing error")
	}
}

func TestProvisionLifecycle(t *testing.T) {
	run := &fakeRunner{upResult: provision.Result{KubeconfigPath: "/tmp/kc.yaml", APIEndpoint: "https://1.2.3.4:6443", ClusterRef: `{"stack":"goose-x"}`}}
	s, kc := newService(t, run)
	_ = kc.Set(TokenKey("hetzner"), "secret-token")
	token := previewToken(t, s)

	nodes := 3
	job, err := s.Provision(context.Background(), api.ProvisionRequest{
		Provider: api.ProvisionRequestProviderHetzner, ConfirmationToken: token, NodeCount: &nodes,
	})
	if err != nil {
		t.Fatalf("provision: %v", err)
	}
	if job.State != api.JobStatePending {
		t.Fatalf("initial state = %s", job.State)
	}
	final := waitForState(t, s, job.Id, api.JobStateSucceeded)
	if final.KubeconfigPath == nil || *final.KubeconfigPath != "/tmp/kc.yaml" {
		t.Fatalf("kubeconfig path = %v", final.KubeconfigPath)
	}
	if run.gotCreds.Token != "secret-token" || run.gotCreds.SSHPublicKey == "" {
		t.Fatalf("creds not passed: %+v", run.gotCreds)
	}
	if run.gotSpec.NodeCount != 3 {
		t.Fatalf("spec node count = %d", run.gotSpec.NodeCount)
	}
}

func TestProvisionFailureRecorded(t *testing.T) {
	run := &fakeRunner{upErr: context.DeadlineExceeded}
	s, kc := newService(t, run)
	_ = kc.Set(TokenKey("hetzner"), "tok")
	token := previewToken(t, s)
	job, err := s.Provision(context.Background(), api.ProvisionRequest{
		Provider: api.ProvisionRequestProviderHetzner, ConfirmationToken: token,
	})
	if err != nil {
		t.Fatalf("provision: %v", err)
	}
	final := waitForState(t, s, job.Id, api.JobStateFailed)
	if final.Error == nil {
		t.Fatalf("expected error recorded")
	}
}

func TestDestroyLifecycle(t *testing.T) {
	run := &fakeRunner{upResult: provision.Result{KubeconfigPath: "/tmp/kc.yaml", ClusterRef: "{}"}}
	s, kc := newService(t, run)
	_ = kc.Set(TokenKey("hetzner"), "tok")
	token := previewToken(t, s)
	job, err := s.Provision(context.Background(), api.ProvisionRequest{
		Provider: api.ProvisionRequestProviderHetzner, ConfirmationToken: token,
	})
	if err != nil {
		t.Fatalf("provision: %v", err)
	}
	waitForState(t, s, job.Id, api.JobStateSucceeded)

	if _, err := s.Destroy(context.Background(), job.Id); err != nil {
		t.Fatalf("destroy: %v", err)
	}
	waitForState(t, s, job.Id, api.JobStateDestroyed)
	// Destroying again conflicts.
	if _, err := s.Destroy(context.Background(), job.Id); err == nil {
		t.Fatalf("expected already-destroyed conflict")
	}
}
