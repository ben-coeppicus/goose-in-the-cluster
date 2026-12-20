package cli

import (
	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
)

// addTargetFlags registers the cluster-selection flags shared by doctor and
// the operator commands. Unset flags fall back to cluster.* in the config
// (env GOOSE_CLUSTER_KUBECONFIG / GOOSE_CLUSTER_CONTEXT, then the file).
func addTargetFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("kubeconfig", "", "kubeconfig path (default: cluster.kubeconfig, then $KUBECONFIG / ~/.kube/config)")
	f.String("context", "", "kubeconfig context (default: cluster.context, then the current context)")
	f.Bool("byo", false, "the cluster is brought by you: safety rails (dry-run preview, disposable acknowledgement) apply")
}

// targetFrom resolves the cluster target from flags > config.
func targetFrom(cmd *cobra.Command) (deploy.Target, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return deploy.Target{}, err
	}
	t := deploy.Target{Kubeconfig: cfg.Cluster.Kubeconfig, Context: cfg.Cluster.Context}
	if v, _ := cmd.Flags().GetString("kubeconfig"); v != "" {
		t.Kubeconfig = v
	}
	if v, _ := cmd.Flags().GetString("context"); v != "" {
		t.Context = v
	}
	t.BYO, _ = cmd.Flags().GetBool("byo")
	return t, nil
}
