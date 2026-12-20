package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-logr/logr"
	"github.com/spf13/cobra"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
	_ "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/hetzner" // register the first provider
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// provisionDeps bundles the player-side provisioning dependencies.
type provisionDeps struct {
	svc *provisionfeat.Service
	st  *localstore.Store
	kc  *keychain.Keychain
}

// buildProvisionDeps opens the local store and keychain under the data dir and
// wires the Pulumi engine. The secrets-provider passphrase is itself kept in
// the keychain (generated on first use).
func buildProvisionDeps(cmd *cobra.Command) (*provisionDeps, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	st, err := localstore.Open(cmd.Context(), filepath.Join(dataDir, "goose.db"))
	if err != nil {
		return nil, fmt.Errorf("open local store: %w", err)
	}
	kc := keychain.New(dataDir)
	passphrase, err := kc.Get("pulumi-passphrase")
	if err != nil {
		passphrase = ids.New()
		if err := kc.Set("pulumi-passphrase", passphrase); err != nil {
			_ = st.Close()
			return nil, err
		}
	}
	engine := engine.NewEngine(
		filepath.Join(dataDir, "pulumi"),
		filepath.Join(dataDir, "workspaces"),
		filepath.Join(dataDir, "kubeconfigs"),
		passphrase, logr.FromSlogHandler(loggerFrom(cmd)),
	)
	return &provisionDeps{svc: provisionfeat.New(st, kc, engine), st: st, kc: kc}, nil
}

func newSessionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "session",
		Short: "Create, join, and end game sessions",
	}
	cmd.AddCommand(newSessionCreateCommand(), newSessionDestroyCommand())
	return cmd
}

func newSessionCreateCommand() *cobra.Command {
	var provider, region, size, hardening string
	var nodes int
	var yes bool
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Provision a disposable cluster for a new session (FR-3/8/112)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			deps, err := buildProvisionDeps(cmd)
			if err != nil {
				return err
			}
			defer func() { _ = deps.st.Close() }()
			ctx := cmd.Context()
			out := cmd.OutOrStdout()

			pv, err := deps.svc.Preview(ctx, previewRequest(provider, region, size, hardening, nodes))
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(out, "Provider: %s\nEstimated cost: %s\nPlanned resources:\n", pv.Provider, pv.EstimatedMonthlyCost)
			for _, c := range pv.Changes {
				_, _ = fmt.Fprintf(out, "  %s %s\n", c.Action, c.Resource)
			}
			if !yes {
				ok, err := confirm(cmd.InOrStdin(), out, "Provision this cluster?")
				if err != nil {
					return err
				}
				if !ok {
					_, _ = fmt.Fprintln(out, "Aborted.")
					return nil
				}
			}
			job, err := deps.svc.Provision(ctx, provisionRequest(provider, region, size, hardening, nodes, *pv.ConfirmationToken))
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(out, "Provisioning job %s started.\n", job.Id)
			final, err := waitForJob(ctx, deps.svc, job.Id, out)
			if err != nil {
				return err
			}
			if final.State == api.JobStateFailed {
				return fmt.Errorf("provisioning failed: %s", derefStr(final.Error))
			}
			_, _ = fmt.Fprintf(out, "Cluster ready. kubeconfig: %s\n", derefStr(final.KubeconfigPath))
			_, _ = fmt.Fprintf(out, "Deploy the operator next: goose operator deploy --kubeconfig %s\n", derefStr(final.KubeconfigPath))
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&provider, "provider", "hetzner", "cloud provider")
	f.StringVar(&region, "region", "", "provider region/location (provider default if empty)")
	f.StringVar(&size, "size", "", "VM size class (provider default if empty)")
	f.StringVar(&hardening, "hardening", "standard", "hardening level: relaxed, standard, hardened")
	f.IntVar(&nodes, "nodes", 3, "total nodes (1 control-plane + workers)")
	f.BoolVar(&yes, "yes", false, "skip the confirmation prompt")
	return cmd
}

func newSessionDestroyCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "destroy JOB_ID",
		Short: "Dispose a provisioned cluster (FR-13)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, err := buildProvisionDeps(cmd)
			if err != nil {
				return err
			}
			defer func() { _ = deps.st.Close() }()
			ctx := cmd.Context()
			out := cmd.OutOrStdout()
			if _, err := deps.svc.Destroy(ctx, args[0]); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(out, "Destroying cluster (job %s)...\n", args[0])
			final, err := waitForJob(ctx, deps.svc, args[0], out)
			if err != nil {
				return err
			}
			if final.State == api.JobStateFailed {
				return fmt.Errorf("destroy failed: %s", derefStr(final.Error))
			}
			_, _ = fmt.Fprintln(out, "Cluster disposed.")
			return nil
		},
	}
}

// newConfigSetTokenCommand stores a provider API token in the OS keychain
// (FR-89). The token is read from stdin so it never lands in shell history.
func newConfigSetTokenCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "set-token PROVIDER",
		Short: "Store a provider API token in the OS keychain (read from stdin)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			provider := args[0]
			if _, ok := engine.Lookup(provider); !ok {
				return fmt.Errorf("unknown provider %q (have %s)", provider, strings.Join(engine.Providers(), ", "))
			}
			data, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				return err
			}
			token := strings.TrimSpace(string(data))
			if token == "" {
				return fmt.Errorf("no token provided on stdin")
			}
			dataDir, err := config.DataDir()
			if err != nil {
				return err
			}
			kc := keychain.New(dataDir)
			if err := kc.Set(provisionfeat.TokenKey(provider), token); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Stored %s token in the keychain.\n", provider)
			return err
		},
	}
}

// waitForJob polls a provisioning job to a terminal state, printing progress.
func waitForJob(ctx context.Context, svc *provisionfeat.Service, jobID string, out io.Writer) (api.ProvisionJob, error) {
	last := ""
	for {
		job, err := svc.GetJob(ctx, jobID)
		if err != nil {
			return job, err
		}
		stage := derefStr(job.Stage)
		if stage != last {
			_, _ = fmt.Fprintf(out, "  [%s] %.0f%%\n", stage, job.Progress)
			last = stage
		}
		switch job.State {
		case api.JobStateSucceeded, api.JobStateFailed, api.JobStateDestroyed:
			return job, nil
		}
		select {
		case <-ctx.Done():
			return job, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func confirm(in io.Reader, out io.Writer, question string) (bool, error) {
	_, _ = fmt.Fprintf(out, "%s [y/N] ", question)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}

func previewRequest(provider, region, size, hardening string, nodes int) api.ProvisionPreviewRequest {
	req := api.ProvisionPreviewRequest{Provider: api.ProvisionPreviewRequestProvider(provider)}
	if region != "" {
		req.Region = &region
	}
	if size != "" {
		req.Size = &size
	}
	if hardening != "" {
		h := api.HardeningLevel(hardening)
		req.Hardening = &h
	}
	req.NodeCount = &nodes
	return req
}

func provisionRequest(provider, region, size, hardening string, nodes int, token string) api.ProvisionRequest {
	req := api.ProvisionRequest{Provider: api.ProvisionRequestProvider(provider), ConfirmationToken: token}
	if region != "" {
		req.Region = &region
	}
	if size != "" {
		req.Size = &size
	}
	if hardening != "" {
		h := api.HardeningLevel(hardening)
		req.Hardening = &h
	}
	req.NodeCount = &nodes
	return req
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
