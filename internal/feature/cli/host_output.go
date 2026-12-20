package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// writeJSON pretty-prints v for -o json (scripting).
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// decodeEnvelope parses the operator's {code,message} error body.
func decodeEnvelope(body []byte) (api.Error, bool) {
	var env api.Error
	if err := json.Unmarshal(body, &env); err != nil || env.Code == "" {
		return env, false
	}
	return env, true
}

// short abbreviates a ULID for tables (full ids still work in arguments).
func short(id string) string {
	if len(id) > 10 {
		return id[len(id)-10:]
	}
	return id
}

// deref returns *p or the zero value.
func deref[T any](p *T) T {
	var z T
	if p == nil {
		return z
	}
	return *p
}

// orDash renders empty strings as an em dash.
func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Local().Format("15:04:05")
}

func fmtTimePtr(t *time.Time) string {
	if t == nil {
		return "—"
	}
	return fmtTime(*t)
}

func fmtRole(r *api.RoleId) string {
	if r == nil {
		return "—"
	}
	return string(*r)
}

func fmtBool(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// printRun renders one run's key facts.
func printRun(w io.Writer, r api.Run) {
	cliui.Title(w, fmt.Sprintf("Run %s — %s", r.Id, r.ModuleTitle))
	cliui.KV(w, "module", string(r.ModuleSlug))
	state := string(r.Phase)
	if deref(r.Paused) {
		state += " (paused)"
	}
	cliui.KV(w, "phase", state)
	cliui.KV(w, "frame", fmt.Sprint(r.Frame))
	cliui.KV(w, "players", fmt.Sprint(r.PlayerCount))
	if r.FlockId != nil {
		cliui.KV(w, "flock", *r.FlockId)
	}
	if r.DayIndex != nil {
		cliui.KV(w, "day", fmt.Sprint(*r.DayIndex))
	}
	if r.CurrentBeatId != nil {
		cliui.KV(w, "beat", *r.CurrentBeatId)
	}
	cliui.KV(w, "chaos", fmt.Sprintf("tier %d · budget %d · %s", r.Chaos.Tier, r.Chaos.BudgetRemaining, r.Chaos.DirectorMode))
	cliui.KV(w, "started", fmtTime(r.StartedAt))
	done := 0
	for _, o := range r.Objectives {
		if o.State == api.ObjectiveStateVerified {
			done++
		}
	}
	cliui.KV(w, "objectives", fmt.Sprintf("%d/%d verified", done, len(r.Objectives)))
	cliui.KV(w, "score", fmt.Sprintf("%.1f", r.Scoreboard.Flock.Total))
}

// printScoreboard renders the flock total and per-player scores.
func printScoreboard(w io.Writer, sb api.Scoreboard) {
	cliui.Title(w, fmt.Sprintf("Scoreboard — flock total %.1f", sb.Flock.Total))
	var dims []string
	for _, d := range sb.Flock.Dimensions {
		dims = append(dims, fmt.Sprintf("%s %.1f", d.Dimension, d.Weighted))
	}
	cliui.Muted(w, "%s", strings.Join(dims, " · "))
	rows := make([][]string, 0, len(sb.Players))
	for _, p := range sb.Players {
		rows = append(rows, []string{fmt.Sprint(deref(p.Rank)), p.DisplayName, short(p.PlayerId), fmtRole(p.Role), fmt.Sprintf("%.1f", p.Total)})
	}
	cliui.Table(w, []string{"RANK", "PLAYER", "ID", "ROLE", "TOTAL"}, rows)
}
