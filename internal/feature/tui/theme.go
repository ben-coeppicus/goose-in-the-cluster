package tui

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// The palette matches internal/platform/cliui so the launcher and the plain
// commands look like one product.
var (
	colAccent  = lipgloss.Color("#F5A623")
	colOK      = lipgloss.Color("#3FB950")
	colWarn    = lipgloss.Color("#D29922")
	colErr     = lipgloss.Color("#F85149")
	colMuted   = lipgloss.Color("#8B949E")
	stTitle    = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stOK       = lipgloss.NewStyle().Foreground(colOK)
	stWarn     = lipgloss.NewStyle().Foreground(colWarn)
	stErr      = lipgloss.NewStyle().Bold(true).Foreground(colErr)
	stMuted    = lipgloss.NewStyle().Foreground(colMuted)
	stLabel    = lipgloss.NewStyle().Foreground(colMuted).Width(10)
	stDialogBd = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colAccent).Padding(1, 2)
)

// formTheme is the huh theme: the stock Charm theme with the goose accent.
var formTheme = huh.ThemeFunc(func(isDark bool) *huh.Styles {
	s := huh.ThemeCharm(isDark)
	s.Focused.Title = s.Focused.Title.Foreground(colAccent)
	s.Focused.SelectSelector = s.Focused.SelectSelector.Foreground(colAccent)
	return s
})
