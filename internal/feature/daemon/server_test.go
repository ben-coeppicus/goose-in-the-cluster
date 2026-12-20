package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/provision"
	_ "github.com/ben-coeppicus/goose-in-the-cluster/internal/provision/hetzner"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type fakeRunner struct{}

func (fakeRunner) Preview(_ context.Context, _ provision.Spec, _ provision.Credentials) (provision.Preview, error) {
	return provision.Preview{
		Changes:       []provision.Change{{Action: "create", Resource: "urn:server", Detail: "hcloud"}},
		EstimatedCost: "≈ €16.47/month",
	}, nil
}

func (fakeRunner) Up(_ context.Context, _ provision.Spec, _ provision.Credentials, progress chan<- provision.Progress) (provision.Result, error) {
	progress <- provision.Progress{Stage: "kubeadm", Percent: 80}
	return provision.Result{KubeconfigPath: "/tmp/kc.yaml", APIEndpoint: "https://1.2.3.4:6443", ClusterRef: "{}"}, nil
}

func (fakeRunner) Destroy(_ context.Context, _ provision.Spec, _ provision.Credentials, _ chan<- provision.Progress) error {
	return nil
}

func newTestServer(t *testing.T) (*httptest.Server, *keychain.Keychain) {
	t.Helper()
	st := testutil.NewLocalStore(t)
	kc := keychain.NewMemory()
	svc := provisionfeat.New(st, kc, fakeRunner{})
	srv := NewServer(Deps{Provision: svc, Store: st, Version: "test"})
	hs := httptest.NewServer(srv.Router())
	t.Cleanup(hs.Close)
	return hs, kc
}

func do(t *testing.T, hs *httptest.Server, method, path string, body any) (int, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, hs.URL+path, rdr)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data
}

func TestHealthAndState(t *testing.T) {
	hs, _ := newTestServer(t)
	if status, _ := do(t, hs, "GET", "/healthz", nil); status != 200 {
		t.Fatalf("healthz = %d", status)
	}
	status, data := do(t, hs, "GET", "/api/v1/local/state", nil)
	if status != 200 {
		t.Fatalf("state = %d: %s", status, data)
	}
	var st api.LocalState
	_ = json.Unmarshal(data, &st)
	if st.GooseVersion != "test" || st.Connection != api.Offline {
		t.Fatalf("state = %+v", st)
	}
}

func TestProvisionFlowOverHTTP(t *testing.T) {
	hs, kc := newTestServer(t)
	_ = kc.Set(provisionfeat.TokenKey("hetzner"), "tok")

	// Preview issues a confirmation token.
	status, data := do(t, hs, "POST", "/api/v1/local/provision/preview", map[string]any{"provider": "hetzner"})
	if status != 200 {
		t.Fatalf("preview = %d: %s", status, data)
	}
	var pv api.ProvisionPreview
	_ = json.Unmarshal(data, &pv)
	if pv.ConfirmationToken == nil {
		t.Fatalf("no token: %s", data)
	}

	// Provision starts a job.
	status, data = do(t, hs, "POST", "/api/v1/local/provision", map[string]any{
		"provider": "hetzner", "confirmationToken": *pv.ConfirmationToken,
	})
	if status != 202 {
		t.Fatalf("provision = %d: %s", status, data)
	}
	var job api.ProvisionJob
	_ = json.Unmarshal(data, &job)

	// Poll until succeeded.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		status, data = do(t, hs, "GET", "/api/v1/local/provision/jobs/"+job.Id, nil)
		if status != 200 {
			t.Fatalf("get job = %d: %s", status, data)
		}
		_ = json.Unmarshal(data, &job)
		if job.State == api.JobStateSucceeded {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if job.State != api.JobStateSucceeded {
		t.Fatalf("job did not succeed: %+v", job)
	}

	// Destroy disposes.
	status, _ = do(t, hs, "POST", "/api/v1/local/provision/jobs/"+job.Id+"/destroy", nil)
	if status != 202 {
		t.Fatalf("destroy = %d", status)
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		_, data = do(t, hs, "GET", "/api/v1/local/provision/jobs/"+job.Id, nil)
		_ = json.Unmarshal(data, &job)
		if job.State == api.JobStateDestroyed {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("job did not destroy: %+v", job)
}

func TestProvisionWithoutTokenConflicts(t *testing.T) {
	hs, kc := newTestServer(t)
	_ = kc.Set(provisionfeat.TokenKey("hetzner"), "tok")
	status, data := do(t, hs, "POST", "/api/v1/local/provision/preview", map[string]any{"provider": "hetzner"})
	if status != 200 {
		t.Fatalf("preview = %d: %s", status, data)
	}
	var pv api.ProvisionPreview
	_ = json.Unmarshal(data, &pv)
	// Remove the token after preview so provision hits the missing-token path.
	_ = kc.Delete(provisionfeat.TokenKey("hetzner"))
	status, _ = do(t, hs, "POST", "/api/v1/local/provision", map[string]any{
		"provider": "hetzner", "confirmationToken": *pv.ConfirmationToken,
	})
	if status != 409 {
		t.Fatalf("expected 409 provider-token-missing, got %d", status)
	}
}
