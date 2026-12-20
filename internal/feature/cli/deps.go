package cli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/go-logr/logr"
	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/auth"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
	_ "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/hetzner" // register the first provider
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// provisioner is the cluster-provisioning surface the CLI uses.
type provisioner interface {
	Preview(ctx context.Context, req api.ProvisionPreviewRequest) (api.ProvisionPreview, error)
	Provision(ctx context.Context, req api.ProvisionRequest) (api.ProvisionJob, error)
	GetJob(ctx context.Context, jobID string) (api.ProvisionJob, error)
	Destroy(ctx context.Context, jobID string) (api.ProvisionJob, error)
}

// operatorSvc is the operator deploy surface (satisfied by *deploy.Service).
type operatorSvc interface {
	Deploy(ctx context.Context, t deploy.Target, o deploy.Options) (*deploy.Result, error)
	Inspect(ctx context.Context, t deploy.Target) (deploy.Status, error)
	Undeploy(ctx context.Context, t deploy.Target, o deploy.UndeployOptions) ([]kube.Object, error)
	Tunnel(ctx context.Context, t deploy.Target) (string, func(), error)
}

// deps bundles everything commands need: the shared on-disk state plus the
// provisioning and operator-deploy services.
type deps struct {
	*local
	prov    provisioner
	provSvc *provisionfeat.Service // concrete service handed to the daemon; nil in tests
	op      operatorSvc
}

// newDeps is the dependency factory; tests replace it with fakes.
var newDeps = buildDeps

// buildDeps opens the local store and keychain under the data dir and wires
// the Pulumi engine. The secrets-provider passphrase is itself kept in the
// keychain (generated on first use).
func buildDeps(cmd *cobra.Command) (*deps, error) {
	l, err := openLocal(cmd)
	if err != nil {
		return nil, err
	}
	passphrase, err := l.kc.Get("pulumi-passphrase")
	if err != nil {
		passphrase = ids.New()
		if err := l.kc.Set("pulumi-passphrase", passphrase); err != nil {
			l.close()
			return nil, err
		}
	}
	eng := engine.NewEngine(
		filepath.Join(l.dataDir, "pulumi"),
		filepath.Join(l.dataDir, "workspaces"),
		filepath.Join(l.dataDir, "kubeconfigs"),
		passphrase, logr.FromSlogHandler(loggerFrom(cmd)),
	)
	svc := provisionfeat.New(l.st, l.kc, eng)
	return &deps{local: l, prov: svc, provSvc: svc, op: deploy.New(auth.NewHostKey)}, nil
}

// withDeps builds the dependencies, runs fn, and releases them.
func withDeps(cmd *cobra.Command, fn func(d *deps) error) error {
	d, err := newDeps(cmd)
	if err != nil {
		return fmt.Errorf("initialise goose: %w", err)
	}
	defer d.close()
	return fn(d)
}
