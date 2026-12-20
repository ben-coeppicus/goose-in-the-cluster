package cli

import (
	"context"
	"log/slog"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Deploy implements daemon.OperatorDeployer (mapping the API request onto
// deploy.Options). A byoConfirmation marks a brought cluster. The returned job
// carries what the deploy result safely yields: the operator URL from the
// result's status and, when a fresh host key was generated, the join code read
// back from the operator.
func (a *adapters) Deploy(ctx context.Context, req api.OperatorDeployRequest) (api.OperatorDeployJob, error) {
	t := a.target(ctx)
	t.Context = req.Context
	opts := deployOptions(a, req)
	if req.ByoConfirmation != nil {
		t.BYO = true
		opts.AcknowledgeDisposable = *req.ByoConfirmation
	}
	job := api.OperatorDeployJob{Id: ids.New(), State: api.JobStateSucceeded, Progress: 1}
	res, err := a.d.op.Deploy(ctx, t, opts)
	if err != nil {
		job.State, job.Error = api.JobStateFailed, ptr.To(err.Error())
		return job, nil
	}
	job.OperatorUrl = ptr.OrNil(res.Status.URL)
	if res.Applied && res.HostKey != "" {
		job.JoinCode = a.readJoinCode(ctx, t, res.HostKey)
	}
	return job, nil
}

// deployOptions maps the API request onto deploy.Options.
func deployOptions(a *adapters, req api.OperatorDeployRequest) deploy.Options {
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
	return opts
}

// readJoinCode logs in as host through a short-lived tunnel and reads the
// session's join code. The host key is used in memory only: it is never logged
// or returned. It is best effort — a failure just leaves the code unset (the
// host can still read it from the session), and only the error is logged.
//
// The operator URL in the job is the deploy result's in-cluster URL, not this
// tunnel's: tunnels are opened on demand by session start, so a URL from one
// that is closed here would be dead on arrival.
func (a *adapters) readJoinCode(ctx context.Context, t deploy.Target, hostKey string) *string {
	log := slog.New(loggerFrom(a.flags))
	url, stop, err := a.d.op.Tunnel(ctx, t)
	if err != nil {
		log.Warn("deploy: join code unavailable (no tunnel)", "error", err)
		return nil
	}
	defer stop()
	anon, err := opclient.NewClient(url, nil)
	if err != nil {
		return nil
	}
	tok, err := anon.HostLogin(ctx, hostKey)
	if err != nil {
		log.Warn("deploy: join code unavailable (host login failed)", "error", err)
		return nil
	}
	host, err := opclient.NewClient(url, opclient.StaticToken(tok.Token))
	if err != nil {
		return nil
	}
	sess, err := host.Session(ctx)
	if err != nil {
		log.Warn("deploy: join code unavailable (session read failed)", "error", err)
		return nil
	}
	return sess.JoinCode
}
