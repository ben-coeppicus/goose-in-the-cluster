package tui

import "charm.land/lipgloss/v2"

const (
	minWidth, minHeight = 60, 16
	maxInner            = 68
)

// innerWidth is the width available to a dialog's content in a terminal that
// is termWidth columns wide.
func innerWidth(termWidth int) int {
	return max(20, min(maxInner, termWidth-10))
}

// dialog draws a bordered box with a title, body and help line, centered in a
// width x height terminal.
func dialog(width, height int, title, body, help string) string {
	content := stTitle.Render(title) + "\n\n" + body
	if help != "" {
		content += "\n\n" + stMuted.Render(help)
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, stDialogBd.Render(content))
}

// tooSmall is shown instead of any screen when the terminal cannot fit one.
func tooSmall(width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center,
		stWarn.Render("terminal too small")+"\n"+stMuted.Render("need at least 60x16"))
}
