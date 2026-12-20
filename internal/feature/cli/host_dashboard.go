package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newHostDashboardCommand() *cobra.Command {
	return &cobra.Command{Use: "dashboard", Short: "Show the host dashboard: runs, flocks, chaos and pending items", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			r, err := h.api.GetHostDashboardWithResponse(ctx, &api.GetHostDashboardParams{})
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() { printDashboard(h, *r.JSON200) })
		})}
}

func printDashboard(h *hostEnv, d api.HostDashboard) {
	s := d.Session
	cliui.Title(h.out, "Host dashboard")
	cliui.KV(h.out, "session", fmt.Sprintf("%s (%s, %d players)", s.Id, s.Phase, s.PlayerCount))
	if s.JoinCode != nil {
		cliui.KV(h.out, "join code", *s.JoinCode)
	}
	cliui.KV(h.out, "pending", fmt.Sprintf("%d flags · %d open honks · %d role requests · metrics consent %s",
		d.Pending.Flags, d.Pending.OpenHonks, d.Pending.RoleRequests, d.Pending.MetricsConsent))
	if ids := deref(d.StrugglingPlayerIds); len(ids) > 0 {
		cliui.Warn(h.out, "%d player(s) struggling: %v (try `goose host assist --player ID`)", len(ids), ids)
	}
	cliui.Title(h.out, "Runs")
	rows := [][]string{}
	for _, r := range d.Runs {
		rows = append(rows, []string{r.Id, r.ModuleTitle, string(r.Phase), fmtBool(deref(r.Paused)),
			fmt.Sprintf("T%d/%d %s", r.Chaos.Tier, r.Chaos.BudgetRemaining, r.Chaos.DirectorMode), fmt.Sprintf("%.1f", r.Scoreboard.Flock.Total)})
	}
	cliui.Table(h.out, []string{"ID", "MODULE", "PHASE", "PAUSED", "CHAOS", "SCORE"}, rows)
	cliui.Title(h.out, "Flocks")
	printFlocks(h, d.Flocks)
}
