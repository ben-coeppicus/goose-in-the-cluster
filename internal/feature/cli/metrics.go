package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newMetricsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "metrics",
		Short: "Anonymous metrics: status, consent and catalog (FR-52)",
	}
	cmd.AddCommand(newMetricsStatusCommand(), newMetricsConsentCommand(), newMetricsCatalogCommand())
	return cmd
}

func newMetricsStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show the consent choice, collector and send counters",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, done, err := clientFor(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.API().GetMetricsStatusWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			m := r.JSON200
			if m == nil {
				return fmt.Errorf("operator returned no metrics status")
			}
			out := cmd.OutOrStdout()
			cliui.Title(out, "Anonymous metrics")
			cliui.KV(out, "Consent", string(m.Consent))
			cliui.KV(out, "Enabled", fmt.Sprint(m.Enabled))
			cliui.KV(out, "Collector", m.Collector)
			cliui.KV(out, "Destination", derefOrDash(m.Destination))
			cliui.KV(out, "Sent / queued", fmt.Sprintf("%d / %d", m.Sent, m.Queued))
			if m.LastError != nil && *m.LastError != "" {
				cliui.Warn(out, "last error: %s", *m.LastError)
			}
			if m.Consent == "unset" {
				cliui.Warn(out, "No choice made yet; play is blocked. Run `goose metrics consent yes|no`.")
			}
			return nil
		},
	}
}

func newMetricsConsentCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "consent yes|no",
		Short:             "Answer the forced metrics yes/no (host only; there is no default)",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: cobra.FixedCompletions([]string{"yes", "no"}, cobra.ShellCompDirectiveNoFileComp),
		RunE: func(cmd *cobra.Command, args []string) error {
			return setMetricsConsent(cmd, args[0])
		},
	}
}

// setMetricsConsent sends the yes/no answer to the operator; shared by
// `goose metrics consent` and `goose config metrics`.
func setMetricsConsent(cmd *cobra.Command, answer string) error {
	var choice api.MetricsConsentRequestChoice
	switch strings.ToLower(answer) {
	case "yes":
		choice = api.MetricsConsentRequestChoiceYes
	case "no":
		choice = api.MetricsConsentRequestChoiceNo
	default:
		return fmt.Errorf("consent must be exactly yes or no, got %q", answer)
	}
	c, done, err := clientFor(cmd)
	if err != nil {
		return err
	}
	defer done()
	r, err := c.API().SetMetricsConsentWithResponse(cmd.Context(), api.MetricsConsentRequest{Choice: choice})
	if err != nil {
		return err
	}
	if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
		return err
	}
	cliui.Success(cmd.OutOrStdout(), "Metrics consent set to %q.", string(choice))
	return nil
}

func newMetricsCatalogCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "catalog",
		Short: "List every metric point goose can send, so you can judge your choice",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, done, err := clientFor(cmd)
			if err != nil {
				return err
			}
			defer done()
			r, err := c.API().GetMetricsCatalogWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
				return err
			}
			if r.JSON200 == nil {
				return fmt.Errorf("operator returned no catalog")
			}
			rows := make([][]string, 0, len(r.JSON200.Points))
			for _, p := range r.JSON200.Points {
				rows = append(rows, []string{string(p.Category), string(p.Name), p.Description})
			}
			cliui.Table(cmd.OutOrStdout(), []string{"CATEGORY", "METRIC", "DESCRIPTION"}, rows)
			return nil
		},
	}
}
