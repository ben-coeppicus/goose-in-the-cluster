// Package provision is the player-side provisioning service: it turns the
// /local/provision API into Pulumi-backed jobs (preview -> provision -> ready
// -> destroy), persists job state in the local store, and reads provider
// credentials from the OS keychain (FR-89). The cluster is disposable (FR-13).
package provision

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/provision"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Runner is the provisioning engine boundary (implemented by provision.Engine).
// It is an interface so the service can be tested without real cloud calls.
type Runner interface {
	Preview(ctx context.Context, spec provision.Spec, creds provision.Credentials) (provision.Preview, error)
	Up(ctx context.Context, spec provision.Spec, creds provision.Credentials, progress chan<- provision.Progress) (provision.Result, error)
	Destroy(ctx context.Context, spec provision.Spec, creds provision.Credentials, progress chan<- provision.Progress) error
}

// Service drives provisioning jobs.
type Service struct {
	st     *localstore.Store
	kc     *keychain.Keychain
	engine Runner

	mu     sync.Mutex
	tokens map[string]provision.Spec // confirmation tokens issued by Preview
}

// New builds the service.
func New(st *localstore.Store, kc *keychain.Keychain, engine Runner) *Service {
	return &Service{st: st, kc: kc, engine: engine, tokens: map[string]provision.Spec{}}
}

// TokenKey is the keychain key for a provider's API token.
func TokenKey(provider string) string { return "provider:" + provider }

// Preview plans the cluster and issues a confirmation token (FR-11/79).
func (s *Service) Preview(ctx context.Context, req api.ProvisionPreviewRequest) (api.ProvisionPreview, error) {
	provider := string(req.Provider)
	if _, ok := provision.Lookup(provider); !ok {
		return api.ProvisionPreview{}, apperr.BadRequest("unknown-provider", fmt.Sprintf("no provider %q", provider))
	}
	spec := specFromFields(ids.New(), provider, req.Region, req.Size, req.NodeCount, req.Hardening)
	token, err := s.kc.Get(TokenKey(provider))
	if err != nil {
		if errors.Is(err, keychain.ErrNotFound) {
			return api.ProvisionPreview{}, apperr.BadRequest("provider-token-missing",
				fmt.Sprintf("set the %s token first (goose config set-token %s)", provider, provider))
		}
		return api.ProvisionPreview{}, apperr.Wrap(err)
	}
	pv, err := s.engine.Preview(ctx, spec, provision.Credentials{Token: token})
	if err != nil {
		return api.ProvisionPreview{}, apperr.Wrap(err)
	}
	confirmToken := ids.New()
	s.mu.Lock()
	s.tokens[confirmToken] = spec
	s.mu.Unlock()

	changes := make([]struct {
		Action   api.ProvisionPreviewChangesAction `json:"action"`
		Detail   *string                           `json:"detail,omitempty"`
		Resource string                            `json:"resource"`
	}, 0, len(pv.Changes))
	for _, c := range pv.Changes {
		changes = append(changes, struct {
			Action   api.ProvisionPreviewChangesAction `json:"action"`
			Detail   *string                           `json:"detail,omitempty"`
			Resource string                            `json:"resource"`
		}{Action: api.ProvisionPreviewChangesAction(c.Action), Detail: strPtr(c.Detail), Resource: c.Resource})
	}
	return api.ProvisionPreview{
		Provider: provider, Changes: changes, EstimatedMonthlyCost: pv.EstimatedCost, ConfirmationToken: &confirmToken,
	}, nil
}

// Provision starts a provisioning job (202). The confirmation token must come
// from a prior Preview; the provider token is read from the keychain.
func (s *Service) Provision(ctx context.Context, req api.ProvisionRequest) (api.ProvisionJob, error) {
	provider := string(req.Provider)
	if _, ok := provision.Lookup(provider); !ok {
		return api.ProvisionJob{}, apperr.BadRequest("unknown-provider", fmt.Sprintf("no provider %q", provider))
	}
	s.mu.Lock()
	_, issued := s.tokens[req.ConfirmationToken]
	delete(s.tokens, req.ConfirmationToken)
	s.mu.Unlock()
	if !issued {
		return api.ProvisionJob{}, apperr.BadRequest("invalid-confirmation-token", "preview the cluster before provisioning")
	}
	token, err := s.kc.Get(TokenKey(provider))
	if err != nil {
		if errors.Is(err, keychain.ErrNotFound) {
			return api.ProvisionJob{}, apperr.Conflict("provider-token-missing",
				fmt.Sprintf("set the %s token first (goose config set-token %s)", provider, provider))
		}
		return api.ProvisionJob{}, apperr.Wrap(err)
	}
	pub, priv, err := provision.NewSSHKey()
	if err != nil {
		return api.ProvisionJob{}, apperr.Wrap(err)
	}
	spec := specFromFields(ids.New(), provider, req.Region, req.Size, req.NodeCount, req.Hardening)
	creds := provision.Credentials{Token: token, SSHPublicKey: pub, SSHPrivateKey: priv}

	now := time.Now().UTC().Format(time.RFC3339)
	row, err := s.st.Q.CreateProvisionJob(ctx, localgen.CreateProvisionJobParams{
		ID: spec.JobID, Provider: provider, State: string(api.JobStatePending),
		Spec: jsonx.ToString(spec), ConfirmationToken: req.ConfirmationToken,
		StackName: "goose-" + spec.JobID, CreatedAt: now,
	})
	if err != nil {
		return api.ProvisionJob{}, apperr.Wrap(err)
	}
	go s.runUp(spec, creds)
	return projectJob(row), nil
}

// GetJob returns a provisioning job's current state.
func (s *Service) GetJob(ctx context.Context, jobID string) (api.ProvisionJob, error) {
	row, err := s.st.Q.GetProvisionJob(ctx, jobID)
	if err != nil {
		return api.ProvisionJob{}, apperr.NotFound("job-not-found", "no such provisioning job")
	}
	return projectJob(row), nil
}

// Destroy disposes a provisioned cluster (202). Ending a session does this
// automatically (FR-78).
func (s *Service) Destroy(ctx context.Context, jobID string) (api.ProvisionJob, error) {
	row, err := s.st.Q.GetProvisionJob(ctx, jobID)
	if err != nil {
		return api.ProvisionJob{}, apperr.NotFound("job-not-found", "no such provisioning job")
	}
	if row.State == string(api.JobStateDestroyed) {
		return api.ProvisionJob{}, apperr.Conflict("already-destroyed", "cluster already disposed")
	}
	if row.State == string(api.JobStateRunning) {
		return api.ProvisionJob{}, apperr.Conflict("job-running", "wait for the job to finish before destroying")
	}
	token, err := s.kc.Get(TokenKey(row.Provider))
	if err != nil {
		return api.ProvisionJob{}, apperr.Conflict("provider-token-missing", "provider token not available")
	}
	var spec provision.Spec
	if err := jsonx.Unmarshal(row.Spec, &spec); err != nil {
		return api.ProvisionJob{}, apperr.Wrap(err)
	}
	spec.JobID = row.ID
	creds := provision.Credentials{Token: token}
	if err := s.st.Q.UpdateProvisionJobProgress(ctx, localgen.UpdateProvisionJobProgressParams{
		State: string(api.JobStateRunning), Progress: row.Progress, Stage: "destroy", ID: row.ID,
	}); err != nil {
		return api.ProvisionJob{}, apperr.Wrap(err)
	}
	go s.runDestroy(spec, creds)
	row, _ = s.st.Q.GetProvisionJob(ctx, jobID)
	return projectJob(row), nil
}

// runUp provisions in the background, streaming progress into the job row.
func (s *Service) runUp(spec provision.Spec, creds provision.Credentials) {
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	_ = s.st.Q.StartProvisionJob(ctx, localgen.StartProvisionJobParams{
		State: string(api.JobStateRunning), StartedAt: &now, ID: spec.JobID,
	})
	progress := make(chan provision.Progress, 64)
	done := make(chan struct{})
	go func() {
		for p := range progress {
			_ = s.st.Q.UpdateProvisionJobProgress(ctx, localgen.UpdateProvisionJobProgressParams{
				State: string(api.JobStateRunning), Progress: p.Percent, Stage: p.Stage, ID: spec.JobID,
			})
		}
		close(done)
	}()
	res, err := s.engine.Up(ctx, spec, creds, progress)
	close(progress)
	<-done
	finished := time.Now().UTC().Format(time.RFC3339)
	if err != nil {
		_ = s.st.Q.FinishProvisionJob(ctx, localgen.FinishProvisionJobParams{
			State: string(api.JobStateFailed), Progress: 0, Stage: "failed", Error: err.Error(),
			FinishedAt: &finished, ID: spec.JobID,
		})
		return
	}
	_ = s.st.Q.FinishProvisionJob(ctx, localgen.FinishProvisionJobParams{
		State: string(api.JobStateSucceeded), Progress: 100, Stage: "ready",
		KubeconfigPath: res.KubeconfigPath, ClusterRef: res.ClusterRef, FinishedAt: &finished, ID: spec.JobID,
	})
}

// runDestroy disposes in the background.
func (s *Service) runDestroy(spec provision.Spec, creds provision.Credentials) {
	ctx := context.Background()
	progress := make(chan provision.Progress, 64)
	done := make(chan struct{})
	go func() {
		for p := range progress {
			_ = s.st.Q.UpdateProvisionJobProgress(ctx, localgen.UpdateProvisionJobProgressParams{
				State: string(api.JobStateRunning), Progress: p.Percent, Stage: "destroy", ID: spec.JobID,
			})
		}
		close(done)
	}()
	err := s.engine.Destroy(ctx, spec, creds, progress)
	close(progress)
	<-done
	finished := time.Now().UTC().Format(time.RFC3339)
	if err != nil {
		_ = s.st.Q.FinishProvisionJob(ctx, localgen.FinishProvisionJobParams{
			State: string(api.JobStateFailed), Stage: "failed", Error: err.Error(), FinishedAt: &finished, ID: spec.JobID,
		})
		return
	}
	_ = s.st.Q.FinishProvisionJob(ctx, localgen.FinishProvisionJobParams{
		State: string(api.JobStateDestroyed), Progress: 100, Stage: "destroyed", FinishedAt: &finished, ID: spec.JobID,
	})
}

// specFromFields builds a provider-agnostic spec, applying defaults.
func specFromFields(jobID, provider string, region, size *string, nodeCount *int, hardening *api.HardeningLevel) provision.Spec {
	spec := provision.Spec{JobID: jobID, Provider: provider, NodeCount: 3, Hardening: "standard"}
	if region != nil {
		spec.Region = *region
	}
	if size != nil {
		spec.Size = *size
	}
	if nodeCount != nil && *nodeCount > 0 {
		spec.NodeCount = *nodeCount
	}
	if hardening != nil {
		spec.Hardening = string(*hardening)
	}
	spec.Name = "goose-" + jobID[:8]
	return spec
}

func projectJob(r localgen.ProvisionJob) api.ProvisionJob {
	j := api.ProvisionJob{
		Id: r.ID, State: api.JobState(r.State), Provider: r.Provider, Progress: float32(r.Progress),
	}
	if r.Stage != "" {
		j.Stage = strPtr(r.Stage)
	}
	if r.KubeconfigPath != "" {
		j.KubeconfigPath = strPtr(r.KubeconfigPath)
	}
	if r.Error != "" {
		j.Error = strPtr(r.Error)
	}
	if r.StartedAt != nil {
		t := parseTime(*r.StartedAt)
		j.StartedAt = &t
	}
	if r.FinishedAt != nil {
		t := parseTime(*r.FinishedAt)
		j.FinishedAt = &t
	}
	return j
}

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

func strPtr(s string) *string { return &s }
