package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// provisionFlags describe the cluster to provision.
type provisionFlags struct {
	provider, region, size, hardening string
	nodes                             int
	yes                               bool
}

func (p *provisionFlags) bind(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringVar(&p.provider, "provider", "hetzner", "cloud provider")
	f.StringVar(&p.region, "region", "", "provider region/location (provider default if empty)")
	f.StringVar(&p.size, "size", "", "VM size class (provider default if empty)")
	f.StringVar(&p.hardening, "hardening", "standard", "hardening level: relaxed, standard, hardened")
	f.IntVar(&p.nodes, "nodes", 3, "total nodes (1 control-plane + workers)")
	f.BoolVarP(&p.yes, "yes", "y", false, "skip confirmation prompts")
}

func (p provisionFlags) previewRequest() api.ProvisionPreviewRequest {
	return api.ProvisionPreviewRequest{
		Provider:  api.ProvisionPreviewRequestProvider(p.provider),
		Region:    ptr.OrNil(p.region),
		Size:      ptr.OrNil(p.size),
		Hardening: hardeningPtr(p.hardening),
		NodeCount: &p.nodes,
	}
}

func (p provisionFlags) request(token string) api.ProvisionRequest {
	return api.ProvisionRequest{
		Provider:          api.ProvisionRequestProvider(p.provider),
		ConfirmationToken: token,
		Region:            ptr.OrNil(p.region),
		Size:              ptr.OrNil(p.size),
		Hardening:         hardeningPtr(p.hardening),
		NodeCount:         &p.nodes,
	}
}

func hardeningPtr(h string) *api.HardeningLevel {
	if h == "" {
		return nil
	}
	return ptr.To(api.HardeningLevel(h))
}

// errAborted marks a user-declined confirmation: nothing was changed.
var errAborted = errors.New("aborted; nothing was changed")

// previewCluster asks the provider what provisioning would do and cost.
func previewCluster(ctx context.Context, d *deps, p provisionFlags) (api.ProvisionPreview, error) {
	pv, err := d.prov.Preview(ctx, p.previewRequest())
	if err != nil {
		return pv, fmt.Errorf("preview cluster: %w (is a token stored? `goose config set-token %s`)", err, p.provider)
	}
	return pv, nil
}

// provisionConfirmed provisions with an already-confirmed preview token and
// waits for the job. Confirming is the caller's job: provisionCluster asks on
// the terminal, the guided launcher asks in its own form.
func provisionConfirmed(ctx context.Context, d *deps, p provisionFlags, token string, out io.Writer) (api.ProvisionJob, error) {
	job, err := d.prov.Provision(ctx, p.request(token))
	if err != nil {
		return api.ProvisionJob{}, err
	}
	cliui.Muted(out, "Provisioning job %s started.", job.Id)
	final, err := waitForJob(ctx, d.prov, job.Id, out)
	if err != nil {
		return final, err
	}
	if err := jobError("provisioning", final); err != nil {
		return final, err
	}
	return final, nil
}

// provisionCluster previews, confirms, provisions and waits for a cluster,
// returning the finished job (with its kubeconfig path).
func provisionCluster(cmd *cobra.Command, d *deps, p provisionFlags) (api.ProvisionJob, error) {
	ctx, out := cmd.Context(), cmd.OutOrStdout()
	pv, err := previewCluster(ctx, d, p)
	if err != nil {
		return api.ProvisionJob{}, err
	}
	cliui.Title(out, "Cluster plan")
	cliui.KV(out, "Provider", pv.Provider)
	cliui.KV(out, "Estimated cost", pv.EstimatedMonthlyCost)
	rows := make([][]string, 0, len(pv.Changes))
	for _, c := range pv.Changes {
		rows = append(rows, []string{string(c.Action), c.Resource})
	}
	cliui.Table(out, []string{"ACTION", "RESOURCE"}, rows)
	if !p.yes {
		ok, err := cliui.Confirm(stdin(cmd), out, "Provision this cluster? It costs real money until destroyed.")
		if err != nil {
			return api.ProvisionJob{}, err
		}
		if !ok {
			return api.ProvisionJob{}, errAborted
		}
	}
	if pv.ConfirmationToken == nil {
		return api.ProvisionJob{}, errors.New("provisioning preview carried no confirmation token")
	}
	return provisionConfirmed(ctx, d, p, *pv.ConfirmationToken, out)
}
