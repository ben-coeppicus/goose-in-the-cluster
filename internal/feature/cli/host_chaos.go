package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newHostChaosCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "chaos", Short: "Tune the chaos director, fire incidents, list incidents"}

	tune := &cobra.Command{Use: "tune", Short: "Set chaos tier, remaining budget or director mode", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			f := h.cmd.Flags()
			body := api.ChaosTuneRequest{}
			if f.Changed("tier") {
				v, _ := f.GetInt("tier")
				body.Tier = &v
			}
			if f.Changed("budget") {
				v, _ := f.GetInt("budget")
				body.BudgetRemaining = &v
			}
			if f.Changed("director") {
				v, _ := f.GetString("director")
				m := api.ChaosTuneRequestDirectorMode(v)
				if !m.Valid() {
					return fmt.Errorf("--director must be adaptive or manual, got %q", v)
				}
				body.DirectorMode = &m
			}
			if body.Tier == nil && body.BudgetRemaining == nil && body.DirectorMode == nil {
				return fmt.Errorf("nothing to tune: pass --tier, --budget and/or --director")
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.TuneChaosWithResponse(ctx, id, body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				c := r.JSON200.Chaos
				cliui.Success(h.out, "Chaos: tier %d · budget %d · %s", c.Tier, c.BudgetRemaining, c.DirectorMode)
			})
		})}
	tune.Flags().Int("tier", 0, "chaos tier")
	tune.Flags().Int("budget", 0, "remaining chaos budget")
	tune.Flags().String("director", "", "director mode: adaptive or manual")

	fire := &cobra.Command{Use: "fire INCIDENT_ID", Short: "Fire a manual incident (confirm)", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			body := api.ManualIncidentRequest{IncidentId: args[0]}
			target, _ := h.cmd.Flags().GetString("target")
			if target != "" {
				body.TargetRef = &target
			}
			if ok, err := h.confirm(fmt.Sprintf("Fire incident %q%s against the play area?", args[0], onTarget(target))); err != nil || !ok {
				return err
			}
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.FireManualIncidentWithResponse(ctx, id, &api.FireManualIncidentParams{IdempotencyKey: idemKey()}, body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON202, func() {
				cliui.Success(h.out, "Incident fired: %s (%s, %s)", r.JSON202.Title, r.JSON202.Severity, r.JSON202.Id)
			})
		})}
	fire.Flags().String("target", "", "target resource, e.g. deployment/checkout")

	incidents := &cobra.Command{Use: "incidents", Short: "List chaos incidents of the run", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			params := &api.ListChaosAlertsParams{}
			if v, _ := h.cmd.Flags().GetString("status"); v != "" {
				st := api.AlertStatus(v)
				params.Status = &st
			}
			r, err := h.api.ListChaosAlertsWithResponse(ctx, id, params)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				rows := [][]string{}
				for _, a := range r.JSON200.Items {
					rows = append(rows, []string{short(a.Id), a.IncidentId, string(a.Layer), string(a.Severity), string(a.Status), orDash(deref(a.TargetRef)), fmtTime(a.FiredAt), fmtTimePtr(a.ContainedAt)})
				}
				cliui.Table(h.out, []string{"ID", "INCIDENT", "LAYER", "SEVERITY", "STATUS", "TARGET", "FIRED", "CONTAINED"}, rows)
			})
		})}
	incidents.Flags().String("status", "", "filter by status")

	cmd.AddCommand(tune, fire, incidents)
	return cmd
}

func onTarget(t string) string {
	if t == "" {
		return ""
	}
	return " on " + t
}
