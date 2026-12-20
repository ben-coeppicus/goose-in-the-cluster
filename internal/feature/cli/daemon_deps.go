package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/access"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/doctor"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// daemonDeps wires daemon.Deps from the CLI's services: operator deploy,
// readiness, tunnelling, credential issuance and cluster disposal.
func (d *deps) daemonDeps(cmd *cobra.Command) daemon.Deps {
	a := &adapters{d: d, flags: cmd}
	return daemon.Deps{
		Provision: d.provSvc, Store: d.st, Keychain: d.kc, Version: buildinfo.Version,
		Deployer: a, Readiness: a, Tunneler: a, Credentials: a, Disposer: a,
		Logger: slog.New(loggerFrom(cmd)),
	}
}

// adapters implements the daemon's operator-side interfaces on top of the
// deploy, doctor, access and provision features.
type adapters struct {
	d     *deps
	flags *cobra.Command
}

var (
	_ daemon.OperatorDeployer  = (*adapters)(nil)
	_ daemon.ReadinessChecker  = (*adapters)(nil)
	_ daemon.Tunneler          = (*adapters)(nil)
	_ daemon.CredentialFetcher = (*adapters)(nil)
	_ daemon.ClusterDisposer   = (*adapters)(nil)
)

// target resolves the cluster to act on: cluster.* config, else the newest
// active session's kubeconfig (the provisioned or brought cluster).
func (a *adapters) target(ctx context.Context) deploy.Target {
	t := deploy.Target{}
	if cfg, err := config.Load(a.flags.Flags()); err == nil {
		t.Kubeconfig, t.Context = cfg.Cluster.Kubeconfig, cfg.Cluster.Context
	}
	if t.Kubeconfig == "" {
		if rows, err := a.d.st.Q.ListActiveLocalSessions(ctx); err == nil && len(rows) > 0 {
			t.Kubeconfig = rows[0].KubeconfigPath
		}
	}
	return t
}

// Status implements daemon.OperatorDeployer.
func (a *adapters) Status(ctx context.Context) (api.OperatorStatus, error) {
	t := a.target(ctx)
	st, err := a.d.op.Inspect(ctx, t)
	if err != nil {
		return api.OperatorStatus{}, err
	}
	out := api.OperatorStatus{
		Deployed: st.Deployed, Healthy: ptr.To(st.Healthy),
		OperatorVersion: ptr.OrNil(st.Version), Context: ptr.OrNil(t.Context),
	}
	return out, nil
}

// Deploy implements daemon.OperatorDeployer (mapping the API request onto
// deploy.Options). A byoConfirmation marks a brought cluster.
func (a *adapters) Deploy(ctx context.Context, req api.OperatorDeployRequest) (api.OperatorDeployJob, error) {
	t := a.target(ctx)
	t.Context = req.Context
	opts := deploy.Options{Version: buildinfo.Version}
	yes := req.MetricsConsent == api.OperatorDeployRequestMetricsConsentYes
	opts.MetricsChoice = &yes
	if cfg, err := config.Load(a.flags.Flags()); err == nil {
		opts.MetricsDestination = cfg.Metrics.Endpoint
	}
	if s := req.SessionSettings; s != nil {
		opts.SessionName = ptr.Deref(s.Name)
		opts.Language = ptr.Deref(s.Language)
		if s.RulesMode != nil {
			opts.RulesMode = string(*s.RulesMode)
		}
		opts.AllowSpectators = ptr.Deref(s.AllowSpectators)
	}
	if req.ByoConfirmation != nil {
		t.BYO = true
		opts.AcknowledgeDisposable = *req.ByoConfirmation
	}
	job := api.OperatorDeployJob{Id: ids.New(), State: api.JobStateSucceeded, Progress: 1}
	if _, err := a.d.op.Deploy(ctx, t, opts); err != nil {
		job.State, job.Error = api.JobStateFailed, ptr.To(err.Error())
	}
	return job, nil
}

// Undeploy implements daemon.OperatorDeployer.
func (a *adapters) Undeploy(ctx context.Context) error {
	_, err := a.d.op.Undeploy(ctx, a.target(ctx), deploy.UndeployOptions{})
	return err
}

// Check implements daemon.ReadinessChecker.
func (a *adapters) Check(ctx context.Context) (api.ReadinessReport, error) {
	return doctor.Run(ctx, a.target(ctx)).API(), nil
}

// Tunnel implements daemon.Tunneler (port-forward to the in-cluster operator).
func (a *adapters) Tunnel(ctx context.Context) (string, func(), error) {
	return a.d.op.Tunnel(ctx, a.target(ctx))
}

// FetchCredentials implements daemon.CredentialFetcher: it generates a key and
// CSR locally (the private key never leaves this machine), has the operator
// sign it, and writes <dataDir>/kubeconfigs/<session>.yaml (0600).
func (a *adapters) FetchCredentials(ctx context.Context, op *opclient.Client, info daemon.SessionInfo) (string, error) {
	me, err := op.API().GetMeWithResponse(ctx, &api.GetMeParams{})
	if err != nil {
		return "", err
	}
	if err := opclient.Check(me.StatusCode(), me.Body); err != nil {
		return "", err
	}
	if me.JSON200 == nil || me.JSON200.Role == nil || *me.JSON200.Role == "" {
		return "", fmt.Errorf("you have no role yet; cluster credentials are issued once the host assigns one")
	}
	keyPEM, csrPEM, err := access.NewCSR(info.PlayerID, string(*me.JSON200.Role))
	if err != nil {
		return "", err
	}
	creds, err := op.IssueCredentials(ctx, string(csrPEM))
	if err != nil {
		return "", err
	}
	kcfg, err := access.BuildKubeconfig(creds, keyPEM, "goose-"+info.SessionID)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(a.d.dataDir, "kubeconfigs")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, info.SessionID+".yaml")
	if err := os.WriteFile(path, kcfg, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// DisposeCluster implements daemon.ClusterDisposer: only goose-provisioned
// clusters are destroyed; brought clusters are left alone (FR-78).
func (a *adapters) DisposeCluster(ctx context.Context, info daemon.SessionInfo) error {
	if info.ProvisionJobID == "" {
		return nil
	}
	job, err := a.d.prov.GetJob(ctx, info.ProvisionJobID)
	if err == nil && job.State == api.JobStateDestroyed {
		return nil // idempotent
	}
	_, err = a.d.prov.Destroy(ctx, info.ProvisionJobID)
	return err
}
