package provision

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-logr/logr"
	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/events"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optdestroy"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optpreview"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
)

// Change is one planned resource transition in a preview.
type Change struct {
	Action   string // create | modify | delete
	Resource string
	Detail   string
}

// Preview is the planned cluster shape plus a display cost estimate.
type Preview struct {
	Changes       []Change
	EstimatedCost string
}

// Engine drives the Pulumi Automation API for registered providers. State is
// kept in a local file backend under stateDir; secrets use a passphrase
// provider. Workspaces and kubeconfigs live under the goose data dir.
type Engine struct {
	stateDir      string // pulumi file backend (stack state)
	workDir       string // per-job workspace dirs
	kubeconfigDir string // written kubeconfigs
	passphrase    string // secrets-provider passphrase
	log           logr.Logger
}

// NewEngine builds an engine. stateDir/workDir/kubeconfigDir are created on
// demand; passphrase protects stack secrets at rest.
func NewEngine(stateDir, workDir, kubeconfigDir, passphrase string, log logr.Logger) *Engine {
	return &Engine{
		stateDir: stateDir, workDir: workDir, kubeconfigDir: kubeconfigDir,
		passphrase: passphrase, log: log,
	}
}

// stack builds (or selects) the Pulumi stack for a job, wiring the local
// backend, passphrase secrets, provider plugins and config.
func (e *Engine) stack(ctx context.Context, spec Spec, creds Credentials) (auto.Stack, Provider, error) {
	p, ok := Lookup(spec.Provider)
	if !ok {
		return auto.Stack{}, nil, fmt.Errorf("unknown provider %q (have %s)", spec.Provider, strings.Join(Providers(), ", "))
	}
	cmd, err := auto.NewPulumiCommand(&auto.PulumiCommandOptions{SkipVersionCheck: true})
	if err != nil {
		return auto.Stack{}, nil, fmt.Errorf("pulumi CLI not available on PATH: %w", err)
	}
	for _, dir := range []string{e.stateDir, e.workDir, e.kubeconfigDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return auto.Stack{}, nil, fmt.Errorf("create dir %s: %w", dir, err)
		}
	}
	workDir := filepath.Join(e.workDir, spec.JobID)
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return auto.Stack{}, nil, fmt.Errorf("create workspace dir: %w", err)
	}
	env := map[string]string{
		"PULUMI_BACKEND_URL":                       "file://" + e.stateDir,
		"PULUMI_CONFIG_PASSPHRASE":                 e.passphrase,
		"PULUMI_SKIP_UPDATE_CHECK":                 "true",
		"PULUMI_AUTOMATION_API_SKIP_VERSION_CHECK": "true",
	}
	s, err := auto.UpsertStackInlineSource(ctx, stackName(spec), "goose", p.Program(spec, creds),
		auto.WorkDir(workDir),
		auto.EnvVars(env),
		auto.SecretsProvider("passphrase"),
		auto.Pulumi(cmd),
	)
	if err != nil {
		return auto.Stack{}, nil, fmt.Errorf("create stack: %w", err)
	}
	for _, pl := range p.Plugins() {
		if err := s.Workspace().InstallPlugin(ctx, pl.Name, pl.Version); err != nil {
			return auto.Stack{}, nil, fmt.Errorf("install plugin %s: %w", pl.Name, err)
		}
	}
	for k, v := range p.Config(spec, creds) {
		if err := s.SetConfig(ctx, k, v); err != nil {
			return auto.Stack{}, nil, fmt.Errorf("set config %s: %w", k, err)
		}
	}
	return s, p, nil
}

func stackName(spec Spec) string { return "goose-" + spec.JobID }

// Preview plans the cluster without creating anything (FR-11/79). It needs the
// provider credentials so the provider config validates during planning.
func (e *Engine) Preview(ctx context.Context, spec Spec, creds Credentials) (Preview, error) {
	s, p, err := e.stack(ctx, spec, creds)
	if err != nil {
		return Preview{}, err
	}
	evCh := make(chan events.EngineEvent, 128)
	var changes []Change
	done := make(chan struct{})
	go func() {
		for ev := range evCh {
			if pre := ev.ResourcePreEvent; pre != nil {
				if action := mapOp(string(pre.Metadata.Op)); action != "" {
					changes = append(changes, Change{
						Action: action, Resource: pre.Metadata.URN, Detail: pre.Metadata.Type,
					})
				}
			}
		}
		close(done)
	}()
	_, err = s.Preview(ctx, optpreview.EventStreams(evCh))
	<-done
	if err != nil {
		return Preview{}, fmt.Errorf("pulumi preview: %w", err)
	}
	return Preview{Changes: changes, EstimatedCost: p.EstimateCost(spec)}, nil
}

// Up provisions the cluster, streaming progress, and writes the kubeconfig
// locally. The returned Result carries the local kubeconfig path.
func (e *Engine) Up(ctx context.Context, spec Spec, creds Credentials, progress chan<- Progress) (Result, error) {
	s, _, err := e.stack(ctx, spec, creds)
	if err != nil {
		return Result{}, err
	}
	evCh := make(chan events.EngineEvent, 128)
	done := make(chan struct{})
	go func() { e.translate(evCh, progress); close(done) }()

	res, err := s.Up(ctx, optup.EventStreams(evCh), optup.ProgressStreams(io.Discard))
	<-done
	if err != nil {
		return Result{}, fmt.Errorf("pulumi up: %w", err)
	}

	kubeconfig, _ := res.Outputs["kubeconfig"].Value.(string)
	apiEndpoint, _ := res.Outputs["apiEndpoint"].Value.(string)
	if kubeconfig == "" {
		return Result{}, fmt.Errorf("program produced no kubeconfig output")
	}
	path := filepath.Join(e.kubeconfigDir, spec.JobID+".yaml")
	if err := os.WriteFile(path, []byte(kubeconfig), 0o600); err != nil {
		return Result{}, fmt.Errorf("write kubeconfig: %w", err)
	}
	ref := fmt.Sprintf(`{"provider":%q,"stack":%q}`, spec.Provider, stackName(spec))
	emit(progress, Progress{Stage: "ready", Percent: 100, Message: "cluster ready"})
	return Result{KubeconfigPath: path, APIEndpoint: apiEndpoint, ClusterRef: ref}, nil
}

// Destroy disposes the provisioned cluster (FR-13). The stack state holds the
// resources; the same provider config is reapplied so credentials resolve.
func (e *Engine) Destroy(ctx context.Context, spec Spec, creds Credentials, progress chan<- Progress) error {
	s, _, err := e.stack(ctx, spec, creds)
	if err != nil {
		return err
	}
	evCh := make(chan events.EngineEvent, 128)
	done := make(chan struct{})
	go func() { e.translate(evCh, progress); close(done) }()
	_, err = s.Destroy(ctx, optdestroy.EventStreams(evCh), optdestroy.ProgressStreams(io.Discard))
	<-done
	if err != nil {
		return fmt.Errorf("pulumi destroy: %w", err)
	}
	return nil
}

// translate converts Pulumi engine events into coarse job progress. Stages
// advance monotonically as resource types appear.
func (e *Engine) translate(ch <-chan events.EngineEvent, out chan<- Progress) {
	stage, pct := "network", 5.0
	for ev := range ch {
		if ev.Error != nil {
			e.log.V(1).Info("pulumi event error", "err", ev.Error.Error())
		}
		if pre := ev.ResourcePreEvent; pre != nil {
			if s, p := stageFor(pre.Metadata.Type); p > pct {
				stage, pct = s, p
			}
			emit(out, Progress{Stage: stage, Percent: pct, Message: string(pre.Metadata.Op) + " " + pre.Metadata.Type})
		}
		if ev.SummaryEvent != nil {
			emit(out, Progress{Stage: "ready", Percent: 100, Message: "update complete"})
		}
	}
}

// stageFor maps a Pulumi resource type to a provisioning stage and floor pct.
func stageFor(resourceType string) (string, float64) {
	switch {
	case strings.Contains(resourceType, "hcloud:index/server"):
		return "vms", 45
	case strings.Contains(resourceType, "command:remote"):
		return "kubeadm", 80
	case strings.Contains(resourceType, "hcloud"):
		return "network", 15
	default:
		return "", 0
	}
}

func mapOp(op string) string {
	switch op {
	case "create":
		return "create"
	case "update", "replace", "update-replace":
		return "modify"
	case "delete":
		return "delete"
	default:
		return ""
	}
}

// emit sends progress without blocking the Pulumi event loop.
func emit(out chan<- Progress, p Progress) {
	if out == nil {
		return
	}
	select {
	case out <- p:
	default:
	}
}
