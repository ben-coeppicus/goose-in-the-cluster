package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
)

func newSessionCreateCommand() *cobra.Command {
	var pf provisionFlags
	var df deployFlags
	var noDeploy bool
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Provision a disposable cluster, deploy the operator and join as host (FR-3/8/112)",
		Long: "Provision a cluster, deploy the operator into it, and join the new session as host.\n\n" +
			"You are asked the anonymous-metrics question first (no default; or pass --metrics yes|no)\n" +
			"so nothing is provisioned that cannot then be deployed. The host key is shown exactly once.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var opts deploy.Options
			if !noDeploy {
				var err error // resolve every choice before spending money
				if opts, err = df.options(cmd, buildinfo.Version); err != nil {
					return err
				}
			}
			return withDeps(cmd, func(d *deps) error { return runSessionCreate(cmd, d, pf, df, opts, noDeploy) })
		},
	}
	pf.bind(cmd)
	df.bind(cmd)
	cmd.Flags().BoolVar(&noDeploy, "no-deploy", false, "stop after provisioning (deploy later with `goose operator deploy`)")
	return cmd
}

func runSessionCreate(cmd *cobra.Command, d *deps, pf provisionFlags, df deployFlags, opts deploy.Options, noDeploy bool) error {
	out := cmd.OutOrStdout()
	job, err := provisionCluster(cmd, d, pf)
	if err != nil {
		return err
	}
	kubeconfig := ptr.Deref(job.KubeconfigPath)
	cliui.Success(out, "Cluster ready. kubeconfig: %s", kubeconfig)
	if noDeploy {
		cliui.Muted(out, "Deploy the operator next: goose operator deploy --kubeconfig %s", kubeconfig)
		return nil
	}
	// From here the cluster exists: failures say how to continue without re-provisioning.
	t := deploy.Target{Kubeconfig: kubeconfig}
	if _, err := bootstrapSession(cmd, d, job.Id, t, df, opts, func(key string) { printHostKey(cmd, key) }); err != nil {
		return fmt.Errorf("%w\n  the cluster is provisioned (job %s, kubeconfig %s): retry `goose operator deploy --kubeconfig %s`, or remove it with `goose session destroy %s`",
			err, job.Id, kubeconfig, kubeconfig, job.Id)
	}
	return nil
}

// bootstrapSession deploys the operator into the cluster t, hands the host key
// to onHostKey the moment it exists (before anything else can fail, since it is
// shown once), registers this machine as host and starts the daemon.
func bootstrapSession(cmd *cobra.Command, d *deps, jobID string, t deploy.Target, df deployFlags, opts deploy.Options, onHostKey func(string)) (hostJoin, error) {
	ctx, out := cmd.Context(), cmd.OutOrStdout()
	res, err := deployOperator(cmd, d, t, opts, df.acknowledgeDisposable)
	if err != nil {
		return hostJoin{}, err
	}
	cliui.Success(out, "goose-operator %s is running.", res.Status.Version)
	if res.HostKey == "" {
		return hostJoin{}, fmt.Errorf("operator already existed, so no new host key exists; join with `goose session join --host-key KEY`")
	}
	onHostKey(res.HostKey)

	url, stop, err := d.op.Tunnel(ctx, t)
	if err != nil {
		return hostJoin{}, err
	}
	defer stop()
	hj, err := registerHost(ctx, d.local, url, res.HostKey, t.Kubeconfig, jobID)
	if err != nil {
		return hostJoin{}, err
	}
	warnIncompatible(cmd, hj.Session.OperatorVersion)
	cliui.Title(out, "Session ready")
	cliui.KV(out, "Session", ptr.Deref(hj.Session.Settings.Name))
	cliui.KV(out, "Session id", hj.Session.Id)
	cliui.KV(out, "Join code", ptr.Deref(hj.Session.JoinCode))
	cliui.Muted(out, "Share the join code; players run: goose session join CODE --operator-url URL")
	return hj, startDaemon(cmd, d, true)
}
