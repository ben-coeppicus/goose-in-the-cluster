package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// compactBelow is the terminal height under which the summary shrinks to the
// essentials so the dialog still fits.
const compactBelow = 32

// summaryText renders what discovery found. Pure, so it is easy to test.
func summaryText(s Snapshot, width, height int) string {
	if height < compactBelow {
		return compactSummary(s, width, height)
	}
	var b strings.Builder
	row := func(label, value string) { b.WriteString(stLabel.Render(label) + value + "\n") }
	wrap := lipgloss.NewStyle().Width(width)

	switch {
	case s.Config.Err != nil:
		row("Config", stErr.Render("problem: ")+wrap.Render(s.Config.Err.Error()))
		b.WriteString(stWarn.Render("  Fix or inspect it with `goose config`; you can still play.") + "\n")
	case s.Config.File != "":
		row("Config", s.Config.File)
	default:
		row("Config", stMuted.Render("defaults (no config file yet)"))
	}

	if s.ChecksRan {
		pass, warn, fail := 0, 0, 0
		for _, c := range s.Checks {
			switch {
			case c.Passed:
				pass++
			case c.Required:
				fail++
			default:
				warn++
			}
		}
		row("Checks", fmt.Sprintf("%d passed, %d warning, %d blocking", pass, warn, fail))
		for _, c := range s.Checks {
			switch {
			case c.Passed:
			case c.Required:
				b.WriteString(wrap.Render(stErr.Render("  ✗ "+c.Name+": ")+c.Detail) + "\n")
			default:
				b.WriteString(wrap.Render(stWarn.Render("  ! "+c.Name+": ")+c.Detail) + "\n")
			}
		}
	} else if s.Probes["doctor"] != nil {
		row("Checks", stWarn.Render("the cluster check did not answer in time"))
	} else {
		row("Checks", stMuted.Render("no cluster configured yet"))
	}

	if len(s.Tokens) > 0 {
		toks := append([]string(nil), s.Tokens...)
		sort.Strings(toks)
		row("Token", strings.Join(toks, ", ")+" stored")
	} else {
		row("Token", stMuted.Render("no provider token yet (asked when you create a cluster)"))
	}

	live := 0
	for _, x := range s.Sessions {
		if !x.Ended {
			live++
		}
	}
	row("Sessions", plural(live, "active session", "active sessions"))
	for _, x := range s.Sessions {
		if x.Ended {
			continue
		}
		role, state := "player", stWarn.Render("unreachable")
		if x.Host {
			role = "host"
		}
		if x.Reachable {
			state = stOK.Render("reachable")
		}
		name := x.Name
		if name == "" {
			name = x.ID
		}
		fmt.Fprintf(&b, "  ● %s (%s), operator %s\n", name, role, state)
	}

	if s.DaemonUp {
		row("Daemon", stOK.Render("running"))
	} else {
		row("Daemon", stMuted.Render("stopped (starts when you join a session)"))
	}

	locked := 0
	for _, m := range s.Modules {
		if m.Locked {
			locked++
		}
	}
	mods := plural(len(s.Modules), "module", "modules") + " available"
	if locked > 0 {
		mods += fmt.Sprintf(" (%d locked)", locked)
	}
	row("Modules", mods)

	names := make([]string, 0, len(s.Probes))
	for n := range s.Probes {
		if n != "config" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		b.WriteString(wrap.Render(stWarn.Render(fmt.Sprintf("! could not check %s: %v", n, s.Probes[n]))) + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// newSummary is the first real screen: what was found, then where to next.
func newSummary(e env, snap Snapshot) screen {
	var chosen Step
	steps := nextSteps(snap)
	opts := make([]huh.Option[Step], len(steps))
	for i, st := range steps {
		opts[i] = huh.NewOption(st.Label, st)
	}
	form := huh.NewForm(huh.NewGroup(
		huh.NewSelect[Step]().Title("Where to next?").Options(opts...).Height(9).Value(&chosen),
	))
	var self *formScreen
	self = newFormScreen("GOOSE — In the Cluster",
		func(w, h int) string { return summaryText(snap, w, h) }, form,
		func() (screen, tea.Cmd) {
			if chosen.Kind == StepQuit {
				return self, tea.Quit
			}
			return route(e, snap, chosen, func() screen { return newDiscoverScreen(e) })
		},
		func() (screen, tea.Cmd) { return self, tea.Quit })
	return self
}

// route opens the flow for a chosen step. toSummary rebuilds the summary for
// flows that return to it.
func route(e env, snap Snapshot, st Step, toSummary func() screen) (screen, tea.Cmd) {
	switch st.Kind {
	case StepCreate:
		return newCreateFlow(e, snap, toSummary), nil
	case StepBYO:
		return newBYOFlow(e, snap, toSummary), nil
	case StepJoin:
		return newJoinFlow(e, snap, toSummary), nil
	case StepContinue:
		for _, x := range snap.Sessions {
			if x.ID == st.SessionID && x.Host {
				return newRunFlow(e, snap, x.ID, toSummary), nil
			}
		}
		return newPlayerView(e, snap, st.SessionID, toSummary), nil
	}
	return toSummary(), nil
}

// compactSummary is the short form: one status line plus every problem.
func compactSummary(s Snapshot, width, height int) string {
	var b strings.Builder
	switch {
	case s.Config.Err != nil:
		b.WriteString(clip(stErr.Render("Config problem: ")+s.Config.Err.Error()+" — see `goose config`", width, 2) + "\n")
	case s.Config.File != "":
		b.WriteString(trunc(stLabel.Render("Config")+s.Config.File, width) + "\n")
	}
	live := 0
	for _, x := range s.Sessions {
		if !x.Ended {
			live++
		}
	}
	parts := []string{plural(live, "session", "sessions"), plural(len(s.Modules), "module", "modules")}
	if len(s.Tokens) > 0 {
		parts = append(parts, "token stored")
	} else {
		parts = append(parts, "no token yet")
	}
	if s.DaemonUp {
		parts = append(parts, "daemon running")
	} else {
		parts = append(parts, "daemon stopped")
	}
	b.WriteString(trunc(stLabel.Render("Status")+strings.Join(parts, " · "), width) + "\n")
	var problems []string
	for _, c := range s.Checks {
		switch {
		case c.Passed:
		case c.Required:
			problems = append(problems, stErr.Render("✗ "+c.Name+": ")+c.Detail)
		default:
			problems = append(problems, stWarn.Render("! "+c.Name+": ")+c.Detail)
		}
	}
	names := make([]string, 0, len(s.Probes))
	for n := range s.Probes {
		if n != "config" && n != "doctor" {
			names = append(names, n)
		}
	}
	if s.Probes["doctor"] != nil {
		problems = append(problems, stWarn.Render("! the cluster check did not answer in time"))
	}
	sort.Strings(names)
	for _, n := range names {
		problems = append(problems, stWarn.Render(fmt.Sprintf("! could not check %s: %v", n, s.Probes[n])))
	}
	// One line each, and only as many as the height leaves room for.
	room := max(1, height-19)
	for i, p := range problems {
		if i == room && len(problems) > room {
			b.WriteString(stMuted.Render(fmt.Sprintf("… and %d more (run `goose doctor`)", len(problems)-room)) + "\n")
			break
		}
		b.WriteString(trunc(p, width) + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
