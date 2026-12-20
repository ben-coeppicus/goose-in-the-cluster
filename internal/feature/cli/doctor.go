package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/doctor"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
)

// runDoctor runs the readiness checks; tests replace it.
var runDoctor = func(ctx context.Context, t deploy.Target) doctor.Report { return doctor.Run(ctx, t) }

func newDoctorCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check that this machine and cluster are ready to play (FR-6/82)",
		Long: "Runs readiness checks (kubeconfig, cluster reachability, credentials, tooling,\n" +
			"cluster version, operator health, CLI/operator compatibility) and checks that the\n" +
			"local daemon is reachable. Exits non-zero when a blocking check fails.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			t, err := targetFrom(cmd)
			if err != nil {
				return err
			}
			rep := runDoctor(cmd.Context(), t)
			if addr, err := daemonAddr(cmd); err == nil {
				up := daemonUp(cmd.Context(), addr)
				detail := "listening on " + addr
				if !up {
					detail = "not running on " + addr + " (starts when you join a session)"
				}
				rep.Checks = append(rep.Checks, doctor.Check{Name: "daemon-reachable", Passed: up, Detail: detail})
			}
			return printReport(cmd, rep)
		},
	}
	addTargetFlags(cmd)
	return cmd
}

// printReport renders a pass/warn/fail table and returns an error when a
// required check failed.
func printReport(cmd *cobra.Command, rep doctor.Report) error {
	out := cmd.OutOrStdout()
	rows := make([][]string, 0, len(rep.Checks))
	blocking := 0
	for _, c := range rep.Checks {
		status := "pass"
		switch {
		case !c.Passed && c.Required:
			status, blocking = "FAIL", blocking+1
		case !c.Passed:
			status = "warn"
		}
		rows = append(rows, []string{status, c.Name, c.Detail})
	}
	cliui.Title(out, "goose doctor")
	cliui.Table(out, []string{"RESULT", "CHECK", "DETAIL"}, rows)
	if blocking > 0 {
		return fmt.Errorf("%d blocking check(s) failed: fix the FAIL rows above, then re-run `goose doctor`", blocking)
	}
	if w := len(rep.Warnings()); w > 0 {
		cliui.Warn(out, "Ready to play, with %d warning(s).", w)
		return nil
	}
	cliui.Success(out, "All checks passed. Ready to play.")
	return nil
}
