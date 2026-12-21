package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// errScreen shows a failure, what state it left, and how to continue.
type errScreen struct {
	title, err, note string
	onBack           func() (screen, tea.Cmd)
	width            int
}

func newErrScreen(title, err, note string, onBack func() (screen, tea.Cmd)) *errScreen {
	return &errScreen{title: title, err: err, note: note, onBack: onBack, width: maxInner}
}

func (s *errScreen) Init() tea.Cmd { return nil }
func (s *errScreen) Title() string { return s.title }

func (s *errScreen) View() string {
	w := lipgloss.NewStyle().Width(s.width)
	out := w.Render(stErr.Render("✗ ") + s.err)
	if s.note != "" {
		out += "\n\n" + w.Render(s.note)
	}
	return out + "\n\n" + stMuted.Render("enter to go back")
}

func (s *errScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		s.width = innerWidth(m.Width)
	case tea.KeyPressMsg:
		if k := m.String(); k == "enter" || k == "esc" {
			return s.onBack()
		}
	}
	return s, nil
}
