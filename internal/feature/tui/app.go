package tui

import (
	"context"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// snapshotMsg carries the finished discovery to the model.
type snapshotMsg struct{ snap Snapshot }

// discoverScreen shows a spinner while Discover runs, then the summary.
type discoverScreen struct {
	e   env
	spn spinner.Model
}

func newDiscoverScreen(e env) *discoverScreen {
	return &discoverScreen{e: e, spn: spinner.New(spinner.WithSpinner(spinner.Dot))}
}

func (d *discoverScreen) Title() string { return "GOOSE — In the Cluster" }
func (d *discoverScreen) Init() tea.Cmd {
	return tea.Batch(d.spn.Tick, func() tea.Msg { return snapshotMsg{Discover(d.e.ctx, d.e.b)} })
}
func (d *discoverScreen) View() string {
	return d.spn.View() + " Looking around: config, cluster, sessions, modules…"
}

func (d *discoverScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case snapshotMsg:
		return newSummary(d.e, m.snap), nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		d.spn, cmd = d.spn.Update(m)
		return d, cmd
	}
	return d, nil
}

// model is the Bubble Tea program: one current screen inside a centered dialog.
type model struct {
	e    env
	w, h int
	cur  screen
}

func newModel(ctx context.Context, b Backend) *model {
	e := env{ctx: ctx, b: b}
	return &model{e: e, cur: newDiscoverScreen(e)}
}

func (m *model) Init() tea.Cmd { return m.cur.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = k.Width, k.Height
	case tea.KeyPressMsg:
		if k.String() == "ctrl+c" {
			if bs, ok := m.cur.(busyScreen); !ok || !bs.Busy() {
				return m, tea.Quit
			}
		}
	}
	next, cmd := m.cur.Update(msg)
	if next == m.cur {
		return m, cmd
	}
	m.cur = next
	next.Update(tea.WindowSizeMsg{Width: m.w, Height: m.h}) // new screens learn the size at once
	return m, tea.Batch(cmd, next.Init())
}

func (m *model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func (m *model) render() string {
	if m.w <= 0 || m.h <= 0 {
		return ""
	}
	if m.w < minWidth || m.h < minHeight {
		return tooSmall(m.w, m.h)
	}
	return dialog(m.w, m.h, m.cur.Title(), m.cur.View(), "esc back · ctrl+c quit")
}
