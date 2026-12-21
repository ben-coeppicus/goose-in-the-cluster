package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	minWidth, minHeight = 80, 24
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
		content += "\n" + stMuted.Render(help)
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, stDialogBd.Render(content))
}

// tooSmall is shown instead of any screen when the terminal cannot fit one.
func tooSmall(width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center,
		stWarn.Render("terminal too small")+"\n"+stMuted.Render("need at least 80x24"))
}

// clip wraps s to width and keeps at most n lines, ending with an ellipsis when
// it had to cut.
func clip(s string, width, n int) string {
	lines := strings.Split(lipgloss.NewStyle().Width(width).Render(s), "\n")
	if len(lines) <= n {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[:n], "\n") + "\n" + stMuted.Render("…")
}

// trunc cuts a single line to width.
func trunc(s string, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}
