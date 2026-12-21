package tui

import (
	"errors"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// hostKeyScreen shows the host key and will not move on until the player picks
// "I saved the host key" (FR-47). No single stray key satisfies it: it is a
// select, not a yes/no, and one ctrl+c warns instead of quitting, because
// quitting throws the one-time key away.
type hostKeyScreen struct {
	*formScreen
	ctrlC int
}

// newHostKey shows r's host key exactly once; title says why it is shown.
func newHostKey(title string, r CreateResult, next func() (screen, tea.Cmd)) screen {
	var saved bool
	form := huh.NewForm(huh.NewGroup(
		huh.NewSelect[bool]().Title("Did you save the host key?").
			Options(huh.NewOption("Not yet", false), huh.NewOption("I saved the host key", true)).
			Value(&saved).
			Validate(func(v bool) error {
				if !v {
					return errors.New("save the host key first: it cannot be recovered")
				}
				return nil
			}),
	))
	intro := func(w, _ int) string {
		box := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(colWarn).Padding(0, 1)
		out := stWarn.Render("HOST KEY — shown once, it cannot be recovered:") + "\n" + box.Render(r.HostKey)
		if r.JoinCode != "" {
			out += "\n" + stLabel.Render("Join code") + r.JoinCode
		}
		if r.SessionID != "" {
			out += "\n" + stLabel.Render("Session") + r.SessionID
		}
		return out
	}
	return &hostKeyScreen{formScreen: newFormScreen(title, intro, form, next, nil)}
}

// Busy keeps ctrl+c with this screen instead of quitting the program.
func (s *hostKeyScreen) Busy() bool { return true }

func (s *hostKeyScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "ctrl+c" {
		s.ctrlC++
		if s.ctrlC >= 2 {
			return s, tea.Quit
		}
		return s, nil
	}
	next, cmd := s.formScreen.Update(msg)
	if next == screen(s.formScreen) {
		return s, cmd
	}
	return next, cmd
}

func (s *hostKeyScreen) View() string {
	v := s.formScreen.View()
	if s.ctrlC > 0 {
		v += "\n" + stWarn.Render("Press ctrl+c again to quit and lose the host key.")
	}
	return v
}
