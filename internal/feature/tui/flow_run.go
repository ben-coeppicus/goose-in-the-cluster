package tui

import (
	"context"
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// newRunFlow is the host's (or solo player's) last stretch: load the session's
// modules, pick one, optionally tune the run, and start it.
func newRunFlow(e env, snap Snapshot, sessionID string, toSummary func() screen) screen {
	toBack := func() (screen, tea.Cmd) { return toSummary(), nil }
	return newProgress(e, "Loading modules…",
		func(ctx context.Context, _ io.Writer) (any, error) {
			mods, err := e.b.Modules(ctx, sessionID)
			if err != nil || len(mods) == 0 {
				return snap.Modules, nil // the operator list failed or is empty: use what discovery found
			}
			return mods, nil
		},
		func(res any, _ error) (screen, tea.Cmd) {
			mods, _ := res.([]ModuleInfo)
			var open, locked []ModuleInfo
			for _, m := range mods {
				if m.Locked {
					locked = append(locked, m)
				} else {
					open = append(open, m)
				}
			}
			if len(open) == 0 {
				return newErrScreen("No modules to play",
					"There are no unlocked modules in this session.",
					"Add a content source:\n  goose content sources add REPO_URL", toBack), nil
			}
			return newModulePicker(e, snap, sessionID, open, locked, toSummary), nil
		})
}

func moduleLabel(m ModuleInfo) string {
	title := m.Title
	if title == "" {
		title = m.Slug
	}
	var meta []string
	for _, s := range []string{m.Company, m.Length, m.Difficulty} {
		if s != "" {
			meta = append(meta, s)
		}
	}
	if len(meta) == 0 {
		return title
	}
	return title + " — " + strings.Join(meta, " · ")
}

// newModulePicker asks for the module, the optional advanced run options and a
// final confirm, then starts the run.
func newModulePicker(e env, snap Snapshot, sessionID string, open, locked []ModuleInfo, toSummary func() screen) screen {
	toBack := func() (screen, tea.Cmd) { return toSummary(), nil }
	opts := make([]huh.Option[string], len(open))
	for i, m := range open {
		opts[i] = huh.NewOption(moduleLabel(m), m.Slug)
	}
	var (
		slug                                                      = open[0].Slug
		advanced, solo                                            bool
		skin, scoring, hardening, chaos, campaign, chapter, flock string
		start                                                     = true
	)
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().Title("Which module do you want to play?").Options(opts...).Height(8).Value(&slug),
			huh.NewConfirm().Title("Change advanced run options?").Description("Skin, scoring, chaos packs and more. No keeps the defaults.").
				Affirmative("Yes").Negative("No").Value(&advanced),
		),
		huh.NewGroup(
			huh.NewConfirm().Title("Solo run (just you)?").Affirmative("Yes").Negative("No").Value(&solo),
			huh.NewInput().Title("Skin").Description("Empty uses the default").Value(&skin),
			huh.NewInput().Title("Scoring variant").Description("Empty uses the default").Value(&scoring),
		).WithHideFunc(func() bool { return !advanced }),
		huh.NewGroup(
			huh.NewSelect[string]().Title("Hardening").Options(
				huh.NewOption("module default", ""),
				huh.NewOption("relaxed", "relaxed"), huh.NewOption("standard", "standard"), huh.NewOption("hardened", "hardened"),
			).Value(&hardening),
			huh.NewInput().Title("Chaos packs").Description("Comma-separated slugs; empty uses the default").Value(&chaos),
		).WithHideFunc(func() bool { return !advanced }),
		huh.NewGroup(
			huh.NewInput().Title("Campaign").Value(&campaign),
			huh.NewInput().Title("Chapter").Value(&chapter),
			huh.NewInput().Title("Flock").Description("Empty means everyone").Value(&flock),
		).WithHideFunc(func() bool { return !advanced }),
		huh.NewGroup(
			huh.NewConfirm().Title("Start the run?").Affirmative("Start").Negative("Back").Value(&start),
		),
	)
	intro := func(w, _ int) string {
		if len(locked) == 0 {
			return ""
		}
		names := make([]string, len(locked))
		for i, m := range locked {
			names[i] = m.Title
			if names[i] == "" {
				names[i] = m.Slug
			}
		}
		return lipgloss.NewStyle().Width(w).Render(stMuted.Render("Locked until you finish earlier modules: " + strings.Join(names, ", ")))
	}
	return newFormScreen("Pick a module", intro, form, func() (screen, tea.Cmd) {
		if !start {
			return newModulePicker(e, snap, sessionID, open, locked, toSummary), nil
		}
		o := RunOptions{Module: slug, Solo: solo, Skin: strings.TrimSpace(skin), Scoring: strings.TrimSpace(scoring),
			Hardening: hardening, Campaign: strings.TrimSpace(campaign), Chapter: strings.TrimSpace(chapter), Flock: strings.TrimSpace(flock)}
		for _, p := range strings.Split(chaos, ",") {
			if p = strings.TrimSpace(p); p != "" {
				o.ChaosPacks = append(o.ChaosPacks, p)
			}
		}
		return newProgress(e, "Starting the run…",
			func(ctx context.Context, _ io.Writer) (any, error) { return e.b.StartRun(ctx, sessionID, o) },
			func(res any, err error) (screen, tea.Cmd) {
				if err != nil {
					return newErrScreen("The run did not start", err.Error(), "", toBack), nil
				}
				return newRunStarted(snap, res.(RunResult)), nil
			}), nil
	}, toBack)
}

// noteScreen shows text and hands Enter to a callback.
type noteScreen struct {
	title, body string
	onEnter     func() (screen, tea.Cmd)
	width       int
}

func (n *noteScreen) Init() tea.Cmd { return nil }
func (n *noteScreen) Title() string { return n.title }
func (n *noteScreen) View() string {
	return lipgloss.NewStyle().Width(n.width).Render(n.body) + "\n\n" + stMuted.Render("enter to finish")
}
func (n *noteScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		n.width = innerWidth(m.Width)
	case tea.KeyPressMsg:
		if m.String() == "enter" {
			return n.onEnter()
		}
	}
	return n, nil
}

// newRunStarted is the success screen: the run, where to play and what to run next.
func newRunStarted(snap Snapshot, r RunResult) screen {
	var b strings.Builder
	b.WriteString(stOK.Render("✓ ") + fmt.Sprintf("Run %s started", r.RunID))
	if r.Title != "" {
		b.WriteString(": " + r.Title)
	}
	b.WriteString("\n\n")
	if snap.Config.DaemonAddr != "" {
		b.WriteString("Play in goose-player: http://" + snap.Config.DaemonAddr + "\n\n")
	}
	b.WriteString("Host controls:\n  goose host run status\n  goose host dashboard\n  goose session list   (the join code for your players)")
	var self *noteScreen
	self = &noteScreen{title: "You're playing", body: b.String(), width: maxInner,
		onEnter: func() (screen, tea.Cmd) { return self, tea.Quit }}
	return self
}
