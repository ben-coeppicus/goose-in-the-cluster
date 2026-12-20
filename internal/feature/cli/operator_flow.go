package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
)

// disposablePhrase is what the owner types to acknowledge a brought cluster is
// disposable (FR-9, NFR-3).
const disposablePhrase = "disposable"

// deployOperator deploys the operator with the mandatory BYO safety rails: a
// dry-run preview is always shown first and the owner must acknowledge the
// cluster is disposable before anything is applied.
func deployOperator(cmd *cobra.Command, d *deps, t deploy.Target, opts deploy.Options, ack bool) (*deploy.Result, error) {
	ctx, out := cmd.Context(), cmd.OutOrStdout()
	if t.BYO {
		dry := opts
		dry.DryRun = true
		pre, err := d.op.Deploy(ctx, t, dry)
		if err != nil {
			return nil, fmt.Errorf("preview deploy: %w", err)
		}
		printPreview(cmd, pre.Preview)
		if !ack {
			ok, err := cliui.ConfirmTyped(stdin(cmd), out,
				"goose will create the objects above in this cluster, which must be one you can throw away.", disposablePhrase)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errors.New("aborted: the cluster was not acknowledged as disposable; nothing was changed")
			}
		}
		opts.AcknowledgeDisposable = true
	}
	cliui.Muted(out, "Deploying goose-operator %s ...", opts.Version)
	res, err := d.op.Deploy(ctx, t, opts)
	if err != nil {
		return nil, fmt.Errorf("deploy operator: %w", err)
	}
	return res, nil
}

// printPreview lists what a deploy touches, the play-area boundary and the
// reset contract (FR-10/11/13).
func printPreview(cmd *cobra.Command, p deploy.Preview) {
	out := cmd.OutOrStdout()
	cliui.Title(out, "Objects this deploy touches")
	rows := make([][]string, 0, len(p.Objects))
	for _, o := range p.Objects {
		rows = append(rows, []string{string(o.Action), o.Kind, o.Namespace, o.Name})
	}
	cliui.Table(out, []string{"ACTION", "KIND", "NAMESPACE", "NAME"}, rows)
	cliui.KV(out, "Play-area boundary", p.Boundary)
	cliui.KV(out, "Reset", p.Reset)
}

// printHostKey shows the host key. It is only ever shown once (FR-47).
func printHostKey(cmd *cobra.Command, key string) {
	out := cmd.OutOrStdout()
	cliui.Warn(out, "HOST KEY (shown once — it cannot be recovered):")
	_, _ = fmt.Fprintf(out, "  %s\n", key)
}
