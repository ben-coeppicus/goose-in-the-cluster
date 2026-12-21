package cli

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/tui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

// validateProviderToken checks a token with its provider; tests replace it.
var validateProviderToken = engine.ValidateToken

// tuiBackend implements tui.Backend by calling the same functions the commands
// call. Each action opens and releases its own dependencies, so merely opening
// the launcher never touches the keychain passphrase or the provisioning engine.
//
// The launcher collects every answer first; the actions pass them explicitly
// (the equivalents of --yes, --metrics and --acknowledge-disposable), so no
// safeguard is skipped: a create without a metrics answer is refused here too.
type tuiBackend struct {
	cmd *cobra.Command

	mu sync.Mutex
	d  *deps // provisioning dependencies, shared from preview to create
}

func newTUIBackend(cmd *cobra.Command) *tuiBackend { return &tuiBackend{cmd: cmd} }

// provDeps returns the provisioning dependencies, opening them on first use.
// A confirmation token lives in the provisioning service that issued it, so the
// preview and the create that redeems it must share one service. Opening is
// lazy so merely launching never creates the keychain passphrase entry.
func (b *tuiBackend) provDeps(ctx context.Context) (*deps, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.d == nil {
		d, err := newDeps(b.actionCmd(ctx, io.Discard))
		if err != nil {
			return nil, fmt.Errorf("initialise goose: %w", err)
		}
		b.d = d
	}
	return b.d, nil
}

// Close releases the dependencies opened for provisioning.
func (b *tuiBackend) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.d != nil {
		b.d.close()
		b.d = nil
	}
}

// actionCmd is a command for one action: the launcher's flags and context, its
// output going to out, and an empty stdin so nothing can wait on a terminal
// prompt (a stray prompt fails closed instead of hanging the UI).
func (b *tuiBackend) actionCmd(ctx context.Context, out io.Writer) *cobra.Command {
	c := &cobra.Command{Use: "goose"}
	c.Flags().AddFlagSet(b.cmd.Flags())
	c.SetContext(ctx)
	c.SetOut(out)
	c.SetErr(out)
	c.SetIn(strings.NewReader(""))
	return c
}

func (b *tuiBackend) Config() tui.ConfigInfo {
	path, _ := config.Path(b.cmd.Flags())
	info := tui.ConfigInfo{}
	if _, err := os.Stat(path); err == nil {
		info.File = path
	}
	cfg, err := config.Load(b.cmd.Flags())
	if err != nil {
		info.Err = err
		return info
	}
	info.DaemonAddr, info.Kubeconfig, info.Context = cfg.Daemon.Addr, cfg.Cluster.Kubeconfig, cfg.Cluster.Context
	info.MetricsEndpoint = cfg.Metrics.Endpoint
	info.SessionDefaults = tui.SessionSettings{
		Name: cfg.Session.Name, Language: cfg.Session.Language,
		RulesMode: cfg.Session.RulesMode, AllowSpectators: cfg.Session.AllowSpectators,
	}
	return info
}

func (b *tuiBackend) Kubeconfigs() []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if p == "" || seen[p] {
			return
		}
		if _, err := os.Stat(p); err == nil {
			seen[p] = true
			out = append(out, p)
		}
	}
	if cfg, err := config.Load(b.cmd.Flags()); err == nil {
		add(cfg.Cluster.Kubeconfig)
	}
	for _, p := range filepath.SplitList(os.Getenv("KUBECONFIG")) {
		add(p)
	}
	if home, err := os.UserHomeDir(); err == nil {
		add(filepath.Join(home, ".kube", "config"))
	}
	return out
}

// Doctor runs the readiness checks when some cluster is configured.
func (b *tuiBackend) Doctor(ctx context.Context) ([]tui.Check, bool) {
	// Only a cluster goose was pointed at (cluster.kubeconfig / --kubeconfig):
	// the default ~/.kube/config is often an unrelated or unreachable cluster,
	// and probing it at every launch is slow and not ours to touch.
	t, err := targetFrom(b.cmd)
	if err != nil || t.Kubeconfig == "" {
		return nil, false
	}
	rep := runDoctor(ctx, t)
	out := make([]tui.Check, len(rep.Checks))
	for i, c := range rep.Checks {
		out[i] = tui.Check{Name: c.Name, Detail: c.Detail, Passed: c.Passed, Required: c.Required}
	}
	return out, true
}

func (b *tuiBackend) ProviderTokens() []string {
	kc, err := openKeychain()
	if err != nil {
		return nil
	}
	var out []string
	for _, p := range providerNames() {
		if v, err := kc.Get(provisionfeat.TokenKey(p)); err == nil && v != "" {
			out = append(out, p)
		}
	}
	return out
}

func (b *tuiBackend) DaemonUp(ctx context.Context) bool {
	addr, err := daemonAddr(b.cmd)
	return err == nil && daemonUp(ctx, addr)
}

// Sessions lists the sessions in the local store and probes each operator.
func (b *tuiBackend) Sessions(ctx context.Context) ([]tui.SessionInfo, error) {
	c := b.actionCmd(ctx, io.Discard)
	l, err := openLocal(c)
	if err != nil {
		return nil, err
	}
	defer l.close()
	rows, err := l.st.Q.ListLocalSessions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]tui.SessionInfo, len(rows))
	var wg sync.WaitGroup
	for i, r := range rows {
		out[i] = tui.SessionInfo{ID: r.SessionID, Name: r.Name, OperatorURL: r.OperatorUrl, Host: r.IsHost != 0, Ended: r.Ended != 0}
		if out[i].Ended {
			continue
		}
		wg.Add(1)
		go func() { defer wg.Done(); out[i].Reachable = operatorReachable(ctx, r.OperatorUrl) }()
	}
	wg.Wait()
	return out, nil
}

// operatorReachable reports whether anything answers at the operator's URL.
func operatorReachable(ctx context.Context, base string) bool {
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+"/healthz", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return true
}

// Modules lists the embedded content, or a session's modules from its operator.
func (b *tuiBackend) Modules(ctx context.Context, sessionID string) ([]tui.ModuleInfo, error) {
	if sessionID == "" {
		bundle, err := pkgcontent.LoadFS(contentfs.Official, contentfs.Root)
		if err != nil {
			return nil, err
		}
		out := make([]tui.ModuleInfo, len(bundle.Modules))
		for i, m := range bundle.Modules {
			out[i] = tui.ModuleInfo{Slug: m.Slug, Title: m.Title, Company: m.CompanySlug, Length: m.LengthBand, Difficulty: m.Difficulty}
		}
		return out, nil
	}
	var out []tui.ModuleInfo
	err := b.withSessionClient(ctx, sessionID, func(c sessionClient) error {
		r, err := c.client.API().ListModulesWithResponse(ctx, &api.ListModulesParams{})
		if err := chk(r, err); err != nil {
			return err
		}
		if r.JSON200 != nil {
			for _, m := range r.JSON200.Items {
				out = append(out, tui.ModuleInfo{Slug: m.Slug, Title: m.Title, Company: m.CompanySlug,
					Length: string(m.LengthBand), Difficulty: string(m.Difficulty), Locked: !m.Unlocked})
			}
		}
		return nil
	})
	return out, err
}

func (b *tuiBackend) StoreToken(ctx context.Context, provider, token string) error {
	p, err := lookupProvider(provider)
	if err != nil {
		return err
	}
	if _, err := validateProviderToken(ctx, p, token); err != nil {
		return fmt.Errorf("%s token not stored: %w", provider, err)
	}
	kc, err := openKeychain()
	if err != nil {
		return err
	}
	return kc.Set(provisionfeat.TokenKey(provider), token)
}

func provisionFlagsFor(s tui.ClusterSpec) provisionFlags {
	return provisionFlags{provider: s.Provider, region: s.Region, size: s.Size, hardening: s.Hardening, nodes: s.Nodes, yes: true}
}

var releaseVersion = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$`)

// gitDescribed matches `git describe` output between tags (-N-gSHA) or a dirty tree.
var gitDescribed = regexp.MustCompile(`-\d+-g[0-9a-f]+|-dirty`)

// isReleaseVersion reports whether v is a published operator image tag: plain
// semver without a leading v (see .goreleaser), not "dev" and not a git-describe string.
func isReleaseVersion(v string) bool {
	return releaseVersion.MatchString(v) && !gitDescribed.MatchString(v)
}

// isDevBuild reports whether this goose's version is not a published release.
// Its operator image would be tagged with that version, which exists only on a
// local kind cluster (`task` loads it); tests replace it.
var isDevBuild = func() bool { return !isReleaseVersion(buildinfo.Version) }

func (b *tuiBackend) PreviewCluster(ctx context.Context, s tui.ClusterSpec) (tui.ClusterPlan, error) {
	// Fail before any spend: a real cluster can never pull the :dev operator image.
	if isDevBuild() {
		return tui.ClusterPlan{}, fmt.Errorf("this goose is a dev build (version %q), so the cluster's operator image would be :%s, which is not published and can never start on a real cluster. "+
			"Install a release build with `task install:release`, or create the cluster from the command line with an explicit image: goose session create --version <release>", buildinfo.Version, buildinfo.Version)
	}
	d, err := b.provDeps(ctx)
	if err != nil {
		return tui.ClusterPlan{}, err
	}
	pv, err := previewCluster(ctx, d, provisionFlagsFor(s))
	if err != nil {
		return tui.ClusterPlan{}, err
	}
	if pv.ConfirmationToken == nil {
		return tui.ClusterPlan{}, fmt.Errorf("provisioning preview carried no confirmation token")
	}
	plan := tui.ClusterPlan{Cost: pv.EstimatedMonthlyCost, Token: *pv.ConfirmationToken}
	for _, c := range pv.Changes {
		plan.Rows = append(plan.Rows, [2]string{string(c.Action), c.Resource})
	}
	return plan, nil
}

// deployFor builds the deploy options from the launcher's answers. The metrics
// answer must have been given (FR-52): there is no default here either.
func deployFor(cmd *cobra.Command, st tui.SessionSettings) (deployFlags, deploy.Options, error) {
	df := deployFlags{
		name: st.Name, language: st.Language, rulesMode: st.RulesMode,
		allowSpectators: st.AllowSpectators, metricsDestination: st.MetricsDestination,
	}
	if !st.MetricsChosen {
		return df, deploy.Options{}, fmt.Errorf("metrics choice required (FR-52): there is no default")
	}
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return df, deploy.Options{}, err
	}
	metrics := st.Metrics
	opts, err := df.optionsWith(cfg, buildinfo.Version, &metrics, func(string) bool { return true })
	return df, opts, err
}

func (b *tuiBackend) CreateCluster(ctx context.Context, s tui.ClusterSpec, plan tui.ClusterPlan, st tui.SessionSettings, out io.Writer) (tui.CreateResult, error) {
	cmd := b.actionCmd(ctx, out)
	df, opts, err := deployFor(cmd, st)
	if err != nil {
		return tui.CreateResult{}, err
	}
	d, err := b.provDeps(ctx)
	if err != nil {
		return tui.CreateResult{}, err
	}
	var res tui.CreateResult
	job, err := provisionConfirmed(ctx, d, provisionFlagsFor(s), plan.Token, out)
	res.JobID, res.Kubeconfig = job.Id, ptr.Deref(job.KubeconfigPath)
	if err != nil {
		return res, err
	}
	hj, err := bootstrapSession(cmd, d, job.Id, deploy.Target{Kubeconfig: res.Kubeconfig}, df, opts,
		func(key string) { res.HostKey = key }) // kept even if a later step fails: it is shown once
	if err != nil {
		return res, err
	}
	res.SessionID, res.JoinCode = hj.Session.Id, ptr.Deref(hj.Session.JoinCode)
	return res, nil
}

func targetFor(t tui.BYOTarget) deploy.Target {
	return deploy.Target{Kubeconfig: t.Kubeconfig, Context: t.Context, BYO: true}
}

func (b *tuiBackend) PreviewBYO(ctx context.Context, t tui.BYOTarget) (tui.BYOPreview, error) {
	var pv tui.BYOPreview
	err := withDeps(b.actionCmd(ctx, io.Discard), func(d *deps) error {
		res, err := d.op.Deploy(ctx, targetFor(t), deploy.Options{DryRun: true, Version: buildinfo.Version})
		if err != nil {
			return fmt.Errorf("preview deploy: %w", err)
		}
		for _, o := range res.Preview.Objects {
			pv.Rows = append(pv.Rows, tui.PreviewRow{Action: string(o.Action), Kind: o.Kind, Name: o.Name})
		}
		pv.Boundary, pv.Reset = res.Preview.Boundary, res.Preview.Reset
		return nil
	})
	return pv, err
}

// DeployBYO deploys into a brought cluster, only with the typed disposable
// acknowledgement (FR-9): the check lives here, not just in the launcher's form.
func (b *tuiBackend) DeployBYO(ctx context.Context, t tui.BYOTarget, st tui.SessionSettings, out io.Writer) (tui.CreateResult, error) {
	if t.Acknowledgement != disposablePhrase {
		return tui.CreateResult{}, fmt.Errorf("aborted: the cluster was not acknowledged as disposable (type %q); nothing was changed", disposablePhrase)
	}
	cmd := b.actionCmd(ctx, out)
	df, opts, err := deployFor(cmd, st)
	if err != nil {
		return tui.CreateResult{}, err
	}
	df.acknowledgeDisposable = true
	res := tui.CreateResult{Kubeconfig: t.Kubeconfig}
	err = withDeps(cmd, func(d *deps) error {
		hj, err := bootstrapSession(cmd, d, "", targetFor(t), df, opts, func(key string) { res.HostKey = key })
		if err != nil {
			return err
		}
		res.SessionID, res.JoinCode = hj.Session.Id, ptr.Deref(hj.Session.JoinCode)
		return nil
	})
	return res, err
}

func (b *tuiBackend) Join(ctx context.Context, in tui.JoinInput, out io.Writer) (tui.JoinResult, error) {
	cmd := b.actionCmd(ctx, out)
	code, link := parseJoinTarget(in.Raw)
	url := in.OperatorURL
	if url == "" {
		url = link
	}
	var res tui.JoinResult
	err := withDeps(cmd, func(d *deps) error {
		if in.HostKey != "" {
			hj, err := joinAsHost(cmd, d, url, in.HostKey, in.Kubeconfig)
			res = tui.JoinResult{SessionID: hj.Session.Id, Role: "host", Host: true}
			return err
		}
		if code == "" {
			return fmt.Errorf("a join code or invite link is required")
		}
		jr, err := joinAsPlayer(cmd, d, daemon.JoinRequest{OperatorURL: url, JoinCode: code, DisplayName: in.DisplayName}, false)
		res = tui.JoinResult{SessionID: jr.Session.SessionID, Role: string(jr.Principal), Host: jr.Principal == api.PrincipalHost}
		if jr.CredentialsError != "" {
			res.Note = "No cluster credentials yet: " + jr.CredentialsError
		}
		return err
	})
	return res, err
}

// sessionClient is an operator client for one stored session, with its row.
type sessionClient struct {
	client *opclient.Client
	row    localgen.LocalSession
}

// withSessionClient runs fn against the operator of a locally stored session.
func (b *tuiBackend) withSessionClient(ctx context.Context, sessionID string, fn func(sessionClient) error) error {
	l, err := openLocal(b.actionCmd(ctx, io.Discard))
	if err != nil {
		return err
	}
	defer l.close()
	row, err := l.st.Q.GetLocalSession(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session %q not found locally (see `goose session list`)", sessionID)
	}
	client, err := clientForSession(l, row)
	if err != nil {
		return err
	}
	return fn(sessionClient{client: client, row: row})
}

func (b *tuiBackend) StartRun(ctx context.Context, sessionID string, o tui.RunOptions) (tui.RunResult, error) {
	var out tui.RunResult
	err := b.withSessionClient(ctx, sessionID, func(c sessionClient) error {
		body := runStartRequest(RunStartOptions{
			Module: o.Module, Flock: o.Flock, Campaign: o.Campaign, Chapter: o.Chapter, Scoring: o.Scoring,
			Skin: o.Skin, Hardening: o.Hardening, ChaosPacks: o.ChaosPacks, Solo: o.Solo,
		})
		r, err := c.client.API().StartRunWithResponse(ctx, &api.StartRunParams{IdempotencyKey: idemKey()}, body)
		if err := chk(r, err); err != nil {
			return err
		}
		out = tui.RunResult{RunID: r.JSON201.Id, Title: r.JSON201.ModuleTitle}
		return nil
	})
	return out, err
}

func (b *tuiBackend) SessionStatus(ctx context.Context, sessionID string) (tui.PlayerStatus, error) {
	var st tui.PlayerStatus
	err := b.withSessionClient(ctx, sessionID, func(c sessionClient) error {
		api2 := c.client.API()
		sr, err := api2.GetSessionWithResponse(ctx, &api.GetSessionParams{})
		if err := chk(sr, err); err != nil {
			return err
		}
		st.Session, st.Phase = c.row.Name, string(sr.JSON200.Phase)
		if st.Session == "" {
			st.Session = sessionID
		}
		st.Ended = sr.JSON200.Phase == api.SessionPhaseEnded || c.row.Ended != 0
		st.Role = "player"
		if c.row.IsHost != 0 {
			st.Role = "host"
		}
		if me, err := api2.GetMeWithResponse(ctx, &api.GetMeParams{}); err == nil && me.JSON200 != nil {
			st.Player = me.JSON200.DisplayName
			if !me.JSON200.IsHost && me.JSON200.Role != nil {
				st.Role = string(*me.JSON200.Role)
			}
		}
		return nil
	})
	return st, err
}
