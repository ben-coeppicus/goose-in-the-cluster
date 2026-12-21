package tui

import (
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var playerSeq atomic.Int64

type (
	statusMsg struct {
		id  int64
		st  PlayerStatus
		err error
	}
	statusTick struct{ id int64 }
)

// playerView shows a player's session: role, phase, and where goose-player is.
// It refreshes every few seconds.
type playerView struct {
	e         env
	id        int64
	sessionID string
	daemon    string
	st        PlayerStatus
	err       error
	loaded    bool
	toSummary func() screen
	width     int
}

func newPlayerView(e env, snap Snapshot, sessionID string, toSummary func() screen) screen {
	return &playerView{e: e, id: playerSeq.Add(1), sessionID: sessionID, daemon: snap.Config.DaemonAddr,
		toSummary: toSummary, width: maxInner}
}

func (p *playerView) Title() string { return "Your session" }

func (p *playerView) Init() tea.Cmd { return tea.Batch(p.fetch(), p.tick()) }

func (p *playerView) fetch() tea.Cmd {
	return func() tea.Msg {
		st, err := p.e.b.SessionStatus(p.e.ctx, p.sessionID)
		return statusMsg{p.id, st, err}
	}
}

func (p *playerView) tick() tea.Cmd {
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg { return statusTick{p.id} })
}

func (p *playerView) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case statusMsg:
		if m.id == p.id {
			p.st, p.err, p.loaded = m.st, m.err, true
		}
	case statusTick:
		if m.id == p.id {
			return p, tea.Batch(p.fetch(), p.tick())
		}
	case tea.WindowSizeMsg:
		p.width = innerWidth(m.Width)
	case tea.KeyPressMsg:
		if k := m.String(); k == "esc" || k == "enter" {
			return p.toSummary(), nil
		}
	}
	return p, nil
}

func (p *playerView) View() string {
	w := lipgloss.NewStyle().Width(p.width)
	switch {
	case !p.loaded:
		return stMuted.Render("Asking the operator…")
	case p.err != nil:
		return w.Render(stErr.Render("✗ ")+p.err.Error()) + "\n\n" + stMuted.Render("esc to go back")
	case p.st.Ended:
		return w.Render(stWarn.Render("This session has ended.")) + "\n\n" + stMuted.Render("esc to go back")
	}
	out := stLabel.Render("Session") + p.st.Session + "\n" +
		stLabel.Render("Your role") + p.st.Role + "\n" +
		stLabel.Render("Phase") + p.st.Phase
	if p.st.Player != "" {
		out += "\n" + stLabel.Render("You") + p.st.Player
	}
	if p.daemon != "" {
		out += "\n\n" + w.Render("Play in goose-player: http://"+p.daemon)
	} else {
		out += "\n\n" + w.Render("goose-player is served by your local daemon; run `goose session status` for its address.")
	}
	out += "\n" + stMuted.Render("The host starts the run; this page updates on its own.")
	return out + "\n\n" + stMuted.Render("esc to go back")
}
