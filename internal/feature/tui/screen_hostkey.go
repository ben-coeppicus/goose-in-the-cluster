package tui

import (
	"errors"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// newHostKey shows the host key exactly once and will not move on until the
// player says they saved it (FR-47).
func newHostKey(r CreateResult, next func() (screen, tea.Cmd)) screen {
	var saved bool
	form := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title("Did you save the host key?").
			Affirmative("I saved it").Negative("Not yet").Value(&saved).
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
	return newFormScreen("Session ready", intro, form, next, nil)
}
