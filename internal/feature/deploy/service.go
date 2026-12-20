package deploy

import (
	"context"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	corev1 "k8s.io/api/core/v1"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
)

// ClientFactory builds a cluster client (and rest config) for a Target.
// Tests inject fakes; the default loads the kubeconfig.
type ClientFactory func(Target) (client.Client, *rest.Config, error)

// Service deploys and manages the operator on a target cluster.
type Service struct {
	clients ClientFactory
	newKey  func() (string, error)
}

// New builds a Service. newHostKey generates a host key when none exists
// (typically auth.NewHostKey).
func New(newHostKey func() (string, error)) *Service {
	return &Service{clients: DefaultClients, newKey: newHostKey}
}

// WithClients overrides the client factory (tests, daemon-held clients).
func (s *Service) WithClients(f ClientFactory) *Service { s.clients = f; return s }

// DefaultClients loads the kubeconfig named by the target.
func DefaultClients(t Target) (client.Client, *rest.Config, error) {
	cfg, err := kube.RestConfig(t.Kubeconfig, t.Context)
	if err != nil {
		return nil, nil, err
	}
	c, err := kube.NewClient(cfg)
	return c, cfg, err
}

// validate enforces the forced choices and BYO safety before any call.
func (o Options) validate(t Target) error {
	if o.MetricsChoice == nil {
		return ErrMetricsChoice
	}
	if *o.MetricsChoice && o.MetricsDestination == "" {
		return ErrMetricsDestination
	}
	if t.BYO && !o.DryRun && !o.AcknowledgeDisposable {
		return ErrNotDisposable
	}
	return nil
}

// Deploy applies the operator manifests and waits for the rollout. On BYO
// targets it always computes the server-side dry-run preview first and
// refuses to apply without the disposable-cluster acknowledgement. With
// opts.DryRun nothing is applied and the exact object list is returned.
func (s *Service) Deploy(ctx context.Context, t Target, opts Options) (*Result, error) {
	if err := opts.validate(t); err != nil {
		return nil, err
	}
	c, _, err := s.clients(t)
	if err != nil {
		return nil, err
	}
	hostKey, fresh, err := s.hostKey(ctx, c, opts)
	if err != nil {
		return nil, err
	}
	manifest, err := render(opts.data(t, hostKey))
	if err != nil {
		return nil, err
	}
	preview, err := s.preview(ctx, c, manifest)
	if err != nil {
		return nil, fmt.Errorf("dry-run preview: %w", err)
	}
	res := &Result{Preview: preview}
	if opts.DryRun {
		return res, nil
	}
	if res.Preview.Objects, err = kube.ApplyYAML(ctx, c, manifest, kube.ApplyOptions{}); err != nil {
		return res, err
	}
	res.Applied = true
	if fresh {
		res.HostKey = hostKey
	}
	timeout := 3 * time.Minute
	if d, err := time.ParseDuration(opts.RolloutTimeout); err == nil && d > 0 {
		timeout = d
	}
	if err := kube.WaitDeploymentReady(ctx, c, Namespace, DeploymentName, timeout); err != nil {
		return res, err
	}
	res.Status, err = InspectClient(ctx, c)
	return res, err
}

// hostKey picks the host key: explicit, else the one already deployed (so a
// redeploy does not orphan the session's key hash), else a fresh one.
// fresh reports whether the caller must surface the key to the owner.
func (s *Service) hostKey(ctx context.Context, c client.Client, o Options) (key string, fresh bool, err error) {
	if o.HostKey != "" {
		return o.HostKey, true, nil
	}
	var sec corev1.Secret
	err = c.Get(ctx, client.ObjectKey{Namespace: Namespace, Name: "goose-operator-host"}, &sec)
	switch {
	case err == nil && len(sec.Data["host-key"]) > 0:
		return string(sec.Data["host-key"]), false, nil
	case err == nil && sec.StringData["host-key"] != "": // fakes skip the server-side conversion
		return sec.StringData["host-key"], false, nil
	case err == nil || apierrors.IsNotFound(err):
		key, err = s.newKey()
		return key, true, err
	}
	return "", false, err
}
